// Records how the original server answers GET /blob.svg for a list of raw
// HTTP requests.
// Usage: bun gen-http.js <port> <group>  (see ./generate.sh)
const fs = require('fs');
const net = require('net');
const path = require('path');

const [port, group] = process.argv.slice(2);

const get = (target, headers = {}) => ({ method: 'GET', target, headers });
const head = (target, headers = {}) => ({ method: 'HEAD', target, headers });

const blobPaths = [
  '/blob.svg', '/blob.svg?seed=1', '/blob.svg?seed=1&fill=ff0000', '/BLOB.SVG?seed=1', '/blob.svg/?seed=1',
  '/blob.svg?seed=%E6%97%A5', '/blob.svg?seed=%F0%9F%98%80', '/blob.svg?seed=%C3%A9&fill=abc', '/blob.svg?seed=a%0Ab',
  '/blob.svg?seed=a%09b', '/blob.svg?seed=a%7Fb', '/blob.svg?seed=a%00b', '/blob.svg?seed=1&seed=2', '/blob.svg?seed[a]=1',
  '/blob.svg?seed[]=1', '/blob.svg?[seed]=x&fill=000', '/blob.svg?extraPoints=abc5', '/blob.svg?extraPoints=-1',
  '/blob.svg?extraPoints=%201', '/blob.svg?extraPoints=0', '/blob.svg?extraPoints=20&seed=z',
  '/blob.svg?size=99999999999999999999999&extraPoints=0', '/blob.svg?size=0', '/blob.svg?size=1e3', '/blob.svg?size=+5',
  '/blob.svg?size=0x10', '/blob.svg?size=-0', '/blob.svg?size=' + '1'.repeat(400), '/blob.svg?randomness=' + '9'.repeat(400),
  '/blob.svg?randomness=0&seed=r', '/blob.svg?randomness=100&seed=r', '/blob.svg?strokeWidth=x1', '/blob.svg?strokeWidth=-5',
  '/blob.svg?strokeWidth=-0', '/blob.svg?stroke=000&strokeWidth=3&seed=s', '/blob.svg?fill=a&fill=b&seed=x',
  '/blob.svg?fill[]=a&fill[]=b', '/blob.svg?fill[a]=b', '/blob.svg?extraPoints[]=3&seed=e', '/blob.svg?seed=%ZZ',
  '/blob.svg?seed=a+b', '/blob.svg?seed=', '/blob.svg?seed', '/blob.svg?&&seed=x&&', '/blob.svg?fill=', '/blob.svg?fill=%23%23f',
  '/blob.svg?fill=%22%3E%3Cscript%3E', '/blob.svg?seed=%C3', '/blob.svg?' + 'seed=' + 'long'.repeat(300),
  '/blob.svg?size=12.9&randomness=3.7&extraPoints=2.2', '/blob.svg?seed=x%2526y',
];

const requests = [];
for (const p of blobPaths) requests.push(get(p));
requests.push(head('/blob.svg?seed=1&fill=fff'));
requests.push(get('/blob.svg?seed=1&fill=fff', { 'If-None-Match': '{{BLOB_ETAG}}' }));
requests.push(get('/blob.svg?seed=1&fill=fff', { 'If-None-Match': 'W/{{BLOB_ETAG}}, "x"' }));
requests.push(get('/blob.svg?seed=1&fill=fff', { 'If-None-Match': '{{BLOB_ETAG}}', 'Cache-Control': 'no-cache' }));
requests.push(get('/blob.svg?seed=1&fill=fff', { 'If-None-Match': '*' }));
requests.push(get('/blob.svg?seed=1&fill=fff', { 'If-Modified-Since': 'Fri, 01 Jan 2100 00:00:00 GMT' }));
requests.push(head('/blob.svg?seed=1&fill=fff', { 'If-None-Match': '{{BLOB_ETAG}}' }));

for (const host of ['blobcdn.com', 'example.com:8080']) {
  requests.push(get('/blob.svg?seed=1&fill=fff', { Host: host }));
}

const send = (req) =>
  new Promise((resolve, reject) => {
    const headers = { Host: 'localhost', ...req.headers, Connection: 'close' };
    let raw = `${req.method} ${req.target} HTTP/1.1\r\n`;
    for (const [k, v] of Object.entries(headers)) raw += `${k}: ${v}\r\n`;
    raw += req.method === 'POST' ? 'Content-Length: 0\r\n\r\n' : '\r\n';
    const socket = net.connect(Number(port), '127.0.0.1');
    const chunks = [];
    socket.on('data', (c) => chunks.push(c));
    socket.on('error', reject);
    socket.on('end', () => resolve(Buffer.concat(chunks)));
    socket.write(Buffer.from(raw, 'latin1'));
  });

const parse = (buf, method) => {
  const split = buf.indexOf('\r\n\r\n');
  const head = buf.subarray(0, split).toString('latin1').split('\r\n');
  let body = buf.subarray(split + 4);
  const status = Number(head[0].split(' ')[1]);
  const headers = {};
  for (const line of head.slice(1)) {
    const i = line.indexOf(':');
    const name = line.slice(0, i).toLowerCase();
    if (['date', 'connection', 'keep-alive', 'transfer-encoding'].includes(name)) continue;
    headers[name] = line.slice(i + 1).trim();
  }
  if (/chunked/i.test(head.join('\n'))) {
    const parts = [];
    let rest = body;
    for (;;) {
      const nl = rest.indexOf('\r\n');
      const size = parseInt(rest.subarray(0, nl).toString(), 16);
      if (!size) break;
      parts.push(rest.subarray(nl + 2, nl + 2 + size));
      rest = rest.subarray(nl + 4 + size);
    }
    body = Buffer.concat(parts);
  }
  if (method === 'HEAD') body = Buffer.alloc(0);
  return { status, headers, body };
};

(async () => {
  const primed = '/blob.svg?seed=1&fill=fff';
  const blobEtag = parse(await send(get(primed)), 'GET').headers.etag;

  const results = [];
  for (const req of requests) {
    const headers = Object.fromEntries(Object.entries(req.headers).map(([k, v]) => [k, v.replaceAll('{{BLOB_ETAG}}', blobEtag)]));
    const res = parse(await send({ ...req, headers }), req.method);
    results.push({
      method: req.method,
      target: req.target,
      headers,
      status: res.status,
      responseHeaders: res.headers,
      body: res.body.toString('latin1'),
    });
  }
  const out = path.join(__dirname, '..', 'golden', `http-${group}.json`);
  const meta = { primed, hostname: require('os').hostname(), env: { POP_ID: process.env.POP_ID || '' } };
  fs.writeFileSync(out, JSON.stringify({ ...meta, results }, null, 1) + '\n');
  console.log(`wrote ${results.length} responses to ${path.basename(out)}`);
})();
