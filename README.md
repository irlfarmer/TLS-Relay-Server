# TLS Relay Server

A high-performance HTTP(S) forwarding proxy written in Go that perfectly masquerades TLS signatures (JA3) and HTTP header structures to bypass advanced anti-bot protections like Shape/F5.

It provides an exact HTTP proxy mirroring layer while wrapping the transmission inside an impersonated TLS tunnel.

## How it works

Unlike standard HTTP proxies, this Relay Server leverages `uTLS` to construct the TLS Client Hello handshake fully dynamically. You make a standard HTTP/1.1 request to the Relay's local port containing special instruction headers (default: `RS-*`), and the Relay translates those instructions into a cryptographic payload.

The relay guarantees:

1. **Header Preservation:** Your custom casing (e.g., `x-dUblrIiu-e`) and strict header ordering are 100% maintained using `bogdanfinn/fhttp`.
2. **Body Preservation:** Your request body is perfectly routed.
3. **Response Mirroring:** The upstream response headers, cookies, and body stream are instantly piped back to the caller.

## Installation

You need Go installed.

```bash
git clone https://github.com/irlfarmer/TLS-Relay-Server.git
cd relay-server
go mod tidy
go build
```

## Running the Server

Start the server locally:

```bash
./relay-server.exe --port 8080 --prefix RS-
```

### CLI Flags

- `--port`: The local port to listen on (Default: `8080`)
- `--prefix`: The prefix for the special instruction headers to intercept. Change this if your upstream app happens to use `RS-` naturally. (Default: `RS-`)
- `--debug`: Enable debug mode to print the exact outbound HTTP request (including preserved headers and casing) to the console.

## Usage

Send requests to `http://localhost:<port>/relay`. Add your `RS-*` routing instructions to the headers. All `RS-*` headers are guaranteed to be stripped before the target ever sees the request.

### Available Instruction Headers

- `RS-Target-Url`: **(Required)** The full HTTPS destination URL.
- `RS-Impersonate`: **(Optional)** A generic pre-validated TLS profile (e.g. `chrome_120`, `chrome_133`, `okhttp4_android_13`).
- `RS-JA3`: **(Optional)** A literal, raw custom JA3 signature string (Overrides `RS-Impersonate`).
- `RS-Proxy`: **(Optional)** Proxies the outbound connection through this `http://user:pass@ip:port` proxy.

### Example Request using cURL

```bash
curl -X GET http://localhost:8080/relay \
  -H "RS-Target-Url: https://tls.browserleaks.com/json" \
  -H "RS-JA3: 771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-... ,0" \
  -H "User-Agent: Southwest/14.6.0 (Android 13)" \
  -H "X-Weird-CaSing: Supported"
```

## JA4 Support

Because JA4 is a one-way mathematical hash of underlying TLS parameters rather than a literal builder string, there is no `RS-JA4` header. If you want to achieve a specific JA4 hash, you must provide its underlying JA3 parameters to `RS-JA3`, and the target server will naturally compute your desired JA4 hash upon receiving it.

## Testing

You can run `node test.js` to see the JA3 masquerading and Header Mirroring in action against HttpBin and BrowserLeaks.
