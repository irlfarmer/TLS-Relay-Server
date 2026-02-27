const http = require('http');

const relayUrl = 'http://localhost:8080/relay';

// Test 1: Hit a TLS inspector to verify the JA3 signature spoofing
const options1 = {
    method: 'GET',
    headers: {
        'RS-Target-Url': 'https://tls.browserleaks.com/json',
        // 'RS-Impersonate': 'chrome_120',
        'User-Agent': 'Southwest/14.6.0 (Android 13)',
        'X-dUblrIiu-e': 'ExamplePayload123',
		'Accept': 'application/json'
    }
};

console.log("✈️  Test 1: Firing Custom JA3 Request to BrowserLeaks TLS Inspector...");

const req1 = http.request(relayUrl, options1, (res) => {
    let data = '';
    
    console.log(`[Relay Response Code]: ${res.statusCode}`);
    
    res.on('data', (chunk) => {
        data += chunk;
    });

    res.on('end', () => {
        try {
            const result = JSON.parse(data);
            console.log("\n✅ [BrowserLeaks Result]:");
            console.log(`   - JA3 Hash: ${result.ja3_hash}`);
            console.log(`   - JA3 String: ${result.ja3_text}`);
			console.log(`   - User-Agent seen by remote: ${result.user_agent}`);
        } catch (e) {
            console.log("\n❌ [Error parsing BrowserLeaks]:", data);
        }

		runTest2();
    });
});

req1.on('error', (e) => {
    console.error(`Problem with request: ${e.message}`);
});
req1.end();

// Test 2: Hit httpbin to verify exact header mirroring and formatting
function runTest2() {
	const options2 = {
		method: 'GET',
		headers: {
			'RS-Target-Url': 'https://httpbin.org/headers',
			// 'RS-Impersonate': 'okhttp4_android_13', // Prebuilt profile
			'User-Agent': 'Southwest/14.6.0 (Android 13)',
			'x-DUB-lri-IU-weird-CASE': 'PreservedExactly',
			'Authorization': 'Bearer test_token'
		}
	};

	console.log("\n\n✈️  Test 2: Firing Header Mirror Test to HttpBin...");

	const req2 = http.request(relayUrl, options2, (res) => {
		let data = '';
		
		console.log(`[Relay Response Code]: ${res.statusCode}`);
		
		res.on('data', (chunk) => {
			data += chunk;
		});

		res.on('end', () => {
			console.log("\n✅ [HttpBin Received Headers] (Notice how RS- headers are gone and casing is preserved!):");
			try {
				const json = JSON.parse(data);
				console.log(JSON.stringify(json.headers, null, 2));
			} catch (e) {
				console.log(data);
			}
		});
	});

	req2.on('error', (e) => {
		console.error(`Problem with request: ${e.message}`);
	});
	req2.end();
}
