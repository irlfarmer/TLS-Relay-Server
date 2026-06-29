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
- `RS-Impersonate`: **(Optional)** A generic pre-validated TLS profile from the supported list below (e.g. `chrome_120`, `chrome_133`, `okhttp4_android_13`). If omitted or invalid, a random profile is selected.
- `RS-JA3`: **(Optional)** A literal, raw custom JA3 signature string (Overrides `RS-Impersonate`).
- `RS-Proxy`: **(Optional)** Proxies the outbound connection through this `http://user:pass@ip:port` proxy.

#### Supported `RS-Impersonate` Profiles (77 values)

- **Chrome (24):** `chrome_103`, `chrome_104`, `chrome_105`, `chrome_106`, `chrome_107`, `chrome_108`, `chrome_109`, `chrome_110`, `chrome_111`, `chrome_112`, `chrome_116_PSK`, `chrome_116_PSK_PQ`, `chrome_117`, `chrome_120`, `chrome_124`, `chrome_130_PSK`, `chrome_131`, `chrome_131_PSK`, `chrome_133`, `chrome_133_PSK`, `chrome_144`, `chrome_144_PSK`, `chrome_146`, `chrome_146_PSK`
- **Brave (2):** `brave_146`, `brave_146_PSK`
- **Safari & iOS / iPad (10):** `safari_15_6_1`, `safari_16_0`, `safari_ipad_15_6`, `safari_ios_15_5`, `safari_ios_15_6`, `safari_ios_16_0`, `safari_ios_17_0`, `safari_ios_18_0`, `safari_ios_18_5`, `safari_ios_26_0`
- **Firefox (16):** `firefox_102`, `firefox_104`, `firefox_105`, `firefox_106`, `firefox_108`, `firefox_110`, `firefox_117`, `firefox_120`, `firefox_123`, `firefox_132`, `firefox_133`, `firefox_135`, `firefox_146_PSK`, `firefox_147`, `firefox_147_PSK`, `firefox_148`
- **Opera (3):** `opera_89`, `opera_90`, `opera_91`
- **OkHttp / Android (7):** `okhttp4_android_7`, `okhttp4_android_8`, `okhttp4_android_9`, `okhttp4_android_10`, `okhttp4_android_11`, `okhttp4_android_12`, `okhttp4_android_13`
- **Mobile Apps & Custom Bots (15):** `zalando_android_mobile`, `zalando_ios_mobile`, `nike_ios_mobile`, `nike_android_mobile`, `mms_ios`, `mms_ios_1`, `mms_ios_2`, `mms_ios_3`, `mesh_ios`, `mesh_ios_1`, `mesh_ios_2`, `mesh_android`, `mesh_android_1`, `mesh_android_2`, `confirmed_ios`, `confirmed_android`, `cloudscraper`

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
