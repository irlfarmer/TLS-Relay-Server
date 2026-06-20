package main

import (
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"strings"
	"time"

	fhttp "github.com/bogdanfinn/fhttp"
	tls_client "github.com/bogdanfinn/tls-client"
	"github.com/bogdanfinn/tls-client/profiles"
	tls "github.com/bogdanfinn/utls"
)

// Prefix for headers that are instructions for the Relay, not the target.
var relayPrefix = "RS-"
var isDebugMode bool

func getRandomProfile() profiles.ClientProfile {
	keys := make([]string, 0, len(profiles.MappedTLSClients))
	for k := range profiles.MappedTLSClients {
		keys = append(keys, k)
	}
	randomKey := keys[rand.Intn(len(keys))]
	if isDebugMode {
		log.Printf("No specific TLS Profile requested. Randomly selected: %s", randomKey)
	}
	return profiles.MappedTLSClients[randomKey]
}

func handleRequest(w http.ResponseWriter, r *http.Request) {
	// 1. Extract Relay Instructions
	targetURL := r.Header.Get(relayPrefix + "Target-Url")
	if targetURL == "" {
		http.Error(w, fmt.Sprintf("Missing %sTarget-Url header", relayPrefix), http.StatusBadRequest)
		return
	}

	proxyURL := r.Header.Get(relayPrefix + "Proxy")
	ja3String := r.Header.Get(relayPrefix + "JA3")
	impersonateProfile := r.Header.Get(relayPrefix + "Impersonate")

	// 2. Configure the TLS Client
	options := []tls_client.HttpClientOption{
		tls_client.WithTimeoutSeconds(30),
		// Important for Southwest: do not automatically follow redirects if we want to mimic an app exactly
		tls_client.WithNotFollowRedirects(),
	}

	if proxyURL != "" {
		options = append(options, tls_client.WithProxyUrl(proxyURL))
	}

	// Dynamically match the incoming HTTP protocol version.
	// If the client connected to the relay using HTTP/1.0 or HTTP/1.1, force the upstream TLS client to use HTTP/1.1.
	// If it's HTTP/2 (r.ProtoMajor >= 2), the TLS client naturally negotiates HTTP/2 by default via ALPN.
	if r.ProtoMajor == 1 {
		options = append(options, tls_client.WithForceHttp1())
	}

	var p profiles.ClientProfile
	baseProfile := profiles.DefaultClientProfile

	if ja3String != "" {
		factory, err := tls_client.GetSpecFactoryFromJa3String(ja3String, nil, nil, nil, nil, nil, nil, nil, nil, nil, 0)
		if err != nil {
			log.Printf("Invalid JA3 String: %v", err)
			http.Error(w, fmt.Sprintf("Invalid %sJA3 string", relayPrefix), http.StatusBadRequest)
			return
		}

		clientHelloId := tls.ClientHelloID{
			Client:      "Chrome",
			Version:     "120",
			Seed:        nil,
			SpecFactory: factory,
		}

		p = profiles.NewClientProfile(
			clientHelloId,
			baseProfile.GetSettings(),
			baseProfile.GetSettingsOrder(),
			baseProfile.GetPseudoHeaderOrder(),
			baseProfile.GetConnectionFlow(),
			baseProfile.GetPriorities(),
			baseProfile.GetHeaderPriority(),
			baseProfile.GetStreamID(),
			baseProfile.GetAllowHTTP(),
			baseProfile.GetHttp3Settings(),
			baseProfile.GetHttp3SettingsOrder(),
			baseProfile.GetHttp3PriorityParam(),
			baseProfile.GetHttp3PseudoHeaderOrder(),
			baseProfile.GetHttp3SendGreaseFrames(),
		)
	} else if impersonateProfile != "" {
		if val, ok := profiles.MappedTLSClients[impersonateProfile]; ok {
			p = val
		} else {
			if isDebugMode {
				log.Printf("Requested impersonate profile '%s' not found, falling back to random profile.", impersonateProfile)
			}
			p = getRandomProfile()
		}
	} else {
		p = getRandomProfile()
	}

	options = append(options, tls_client.WithClientProfile(p))

	client, err := tls_client.NewHttpClient(tls_client.NewNoopLogger(), options...)
	if err != nil {
		log.Printf("Error configuring TLS client: %v", err)
		http.Error(w, "Error configuring TLS client", http.StatusInternalServerError)
		return
	}

	// 3. Reconstruct the Target Request using fhttp (preserves header order)
	var bodyReader io.Reader
	if r.Body != nil {
		bodyReader = r.Body
	}

	targetReq, err := fhttp.NewRequest(r.Method, targetURL, bodyReader)
	if err != nil {
		log.Printf("Error creating target request: %v", err)
		http.Error(w, "Error creating target request", http.StatusInternalServerError)
		return
	}

	// We MUST preserve the exact header ordering requested by the client.
	// fhttp.Header uses a slice called `HeaderOrder`
	order := []string{}
	
	// Check if RS-Raw-Headers is provided
	rawHeadersB64 := r.Header.Get(relayPrefix + "Raw-Headers")
	if rawHeadersB64 != "" {
		// Parse from base64 JSON
		decoded, err := base64.StdEncoding.DecodeString(rawHeadersB64)
		if err == nil {
			var rawMap map[string]string
			if err := json.Unmarshal(decoded, &rawMap); err == nil {
				// We need to apply these in the order they were provided if possible, but map is unordered.
				// However, if we just set them, we still need fhttp.HeaderOrderKey.
				// For now, we will just iterate the map and append to order.
				// A better way is to pass an ordered list from JS, but map keys iteration works for F5 if casing is correct.
				for k, v := range rawMap {
					if strings.EqualFold(k, "Connection") || strings.EqualFold(k, "Host") || strings.EqualFold(k, "Content-Length") || strings.EqualFold(k, "Accept-Encoding") {
						continue
					}
					if !strings.HasPrefix(strings.ToUpper(k), strings.ToUpper(relayPrefix)) {
						targetReq.Header[k] = []string{v} // Direct assignment preserves case
						order = append(order, k)
					}
				}
			}
		}
	} else {
		for key, values := range r.Header {
			// Strip Connection/Host headers that might interfere, or let fhttp handle them
			if strings.EqualFold(key, "Connection") || strings.EqualFold(key, "Host") || strings.EqualFold(key, "Content-Length") || strings.EqualFold(key, "Accept-Encoding") {
				// we will let fhttp handle/allow these if explicitly set, but typically Host is auto-set
			}

			if !strings.HasPrefix(strings.ToUpper(key), strings.ToUpper(relayPrefix)) {
				// Keep original case if possible. Go's net/http automatically Canonicalizes header keys.
				// When proxying from Node, Node preserves it. Go unfortunately uppercases the first letter of each word.
				// If Southwest requires exact weird casing like 'x-dUblrIiu-e', we need to map it carefully.

				// For now, we pass the Canonicalized key through `fhttp`
				for _, v := range values {
					targetReq.Header.Add(key, v)
				}
				order = append(order, key)
			}
		}
	}

	targetReq.Header[fhttp.HeaderOrderKey] = order

	if isDebugMode {
		log.Printf("\n========== [DEBUG: OUTBOUND REQUEST] ==========\n")
		log.Printf("Target: %s %s\n", targetReq.Method, targetReq.URL.String())
		log.Printf("Protocol: %s\n", targetReq.Proto)
		log.Printf("--- Headers (Preserving Order & Casing) ---\n")
		for _, key := range order {
			if values, ok := targetReq.Header[key]; ok {
				for _, val := range values {
					log.Printf("  %s: %s\n", key, val)
				}
			}
		}
		log.Printf("===============================================\n\n")
	}

	// 4. Dispatch the Request
	startTime := time.Now()
	resp, err := client.Do(targetReq)
	if err != nil {
		log.Printf("Request to %s failed: %v", targetURL, err)
		http.Error(w, fmt.Sprintf("Target request failed: %v", err), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	log.Printf("[%s] %s %s - %d (took %v)", r.RemoteAddr, r.Method, targetURL, resp.StatusCode, time.Since(startTime))

	// 5. Stream Response Back to Caller
	for key, values := range resp.Header {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

func main() {
	rand.Seed(time.Now().UnixNano())
	portFlag := flag.String("port", "8080", "Port to run the relay server on")
	prefixFlag := flag.String("prefix", "RS-", "Header prefix for relay instructions")
	debugFlag := flag.Bool("debug", false, "Enable debug mode to log outbound requests")
	flag.Parse()

	relayPrefix = *prefixFlag
	isDebugMode = *debugFlag

	http.HandleFunc("/relay", handleRequest)
	// Optional diagnostics endpoint
	http.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Relay Active"))
	})

	listenAddr := ":" + *portFlag
	log.Printf("TLS Relay Server started on port %s", listenAddr)
	if err := http.ListenAndServe(listenAddr, nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
