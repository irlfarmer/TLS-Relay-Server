const fs = require('fs');
const http = require('http');

const csvContent = fs.readFileSync('C:/Frida/sensor-server/southwest_bulk_1782574249009.csv', 'utf8');
const lines = csvContent.split('\n').filter(l => l.trim().length > 0);
const headersList = lines[0].split(',');

// Parse line 1 (second row, index 1)
// Since values might contain commas inside quotes or base64, let's do a simple CSV parser
function parseCSVRow(row) {
    const result = [];
    let current = '';
    let inQuotes = false;
    for (let i = 0; i < row.length; i++) {
        const char = row[i];
        if (char === '"') {
            inQuotes = !inQuotes;
        } else if (char === ',' && !inQuotes) {
            result.push(current);
            current = '';
        } else {
            current += char;
        }
    }
    result.push(current);
    return result;
}

const rowValues = parseCSVRow(lines[1]);
const rowData = {};
headersList.forEach((h, i) => {
    rowData[h.trim()] = rowValues[i] ? rowValues[i].trim() : '';
});

console.log("Parsed row data keys:", Object.keys(rowData));

// Construct request headers for relay server
const reqHeaders = {
    'RS-Target-Url': 'https://mobile.southwest.com/api/security/v4/security/token',
    'RS-Proxy': 'http://geonode_user_LjoIpFMJui-type-residential-country-us:f68aa5be-cd50-4857-8a3d-3b49406266ca@proxy.geonode.io:9000'
};

// Add headers from CSV
for (const [key, val] of Object.entries(rowData)) {
    if (val) {
        reqHeaders[key] = val;
    }
}

// Generate random username and password
const randUser = Math.floor(100000000 + Math.random() * 900000000);
const randPass = 'TestPass' + Math.floor(10 + Math.random() * 90) + '!';
const body = `username=${randUser}&password=${randPass}&client_id=1e5f626c-7132-4bed-89f3-17066449b446&scope=openid&response_type=id_token%20swa_token&site=api-extensions`;

reqHeaders['Content-Length'] = Buffer.byteLength(body);

console.log("\n--- Sending request to relay server ---");
console.log("Headers being sent:", JSON.stringify(reqHeaders, null, 2));

const options = {
    hostname: 'localhost',
    port: 8080,
    path: '/relay',
    method: 'POST',
    headers: reqHeaders
};

const req = http.request(options, (res) => {
    console.log(`\nSTATUS: ${res.statusCode}`);
    console.log(`HEADERS: ${JSON.stringify(res.headers)}`);
    let resBody = '';
    res.on('data', (chunk) => { resBody += chunk; });
    res.on('end', () => {
        console.log(`BODY: ${resBody}`);
    });
});

req.on('error', (e) => {
    console.error(`problem with request: ${e.message}`);
});

req.write(body);
req.end();
