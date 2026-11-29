// Records golden outputs of the JavaScript building blocks the Go port
// reimplements. Run through ./generate.sh (on musl, like production).
const fs = require('fs');
const path = require('path');
const blobs2 = require('blobs/v2');
const randomColor = require('randomcolor');
const qs = require('qs');
const encodeUrl = require('encodeurl');

const out = path.join(__dirname, '..', 'golden');

// Deterministic input generator (no dependency on Math.random).
let state = 0x9e3779b9;
const next = () => {
  state = (Math.imul(state, 1664525) + 1013904223) >>> 0;
  return state / 4294967296;
};

const f64 = new Float64Array(1);
const u64 = new BigUint64Array(f64.buffer);
const hex = (x) => {
  f64[0] = x;
  return u64[0].toString(16).padStart(16, '0');
};

// --- libm: x y sin(x) cos(x) tan(x) atan2(y, x) as raw bits ---------------
const libmInputs = [];
for (let i = 0; i < 4000; i++) libmInputs.push([(next() - 0.5) * 20, (next() - 0.5) * 20]);
for (let i = 0; i < 500; i++) libmInputs.push([(next() - 0.5) * 2e5, (next() - 0.5) * 3]);
for (let i = 0; i < 300; i++) libmInputs.push([(next() - 0.5) * 1e-6, (next() - 0.5) * 1e-9]);
for (let n = 3; n <= 40; n++) {
  const angle = (Math.PI * 2) / n;
  for (let i = 0; i <= n; i++) libmInputs.push([i * angle, angle / 4]);
  libmInputs.push([angle / 4, angle / 2]);
  libmInputs.push([angle / 2, -angle]);
}
for (const k of [1, 2, 3, 4, 5, 6, 7, 8, 9]) {
  const x = (k * Math.PI) / 2;
  libmInputs.push([x, -x], [-x, x], [x + 1e-12, x - 1e-12]);
}
libmInputs.push([0, 0], [-0, -0], [1, 1], [Infinity, -Infinity], [NaN, 1], [1e300, -1e-300]);
const libm = libmInputs.map(([x, y]) =>
  [hex(x), hex(y), hex(Math.sin(x)), hex(Math.cos(x)), hex(Math.tan(x)), hex(Math.atan2(y, x))].join(' '),
);
fs.writeFileSync(path.join(out, 'libm.txt'), libm.join('\n') + '\n');

// --- Number.prototype.toString ---------------------------------------------
const numbers = [0, -0, 1, -1, 0.1, 1 / 3, 1e21, 1e-7, 123456789012345680000, 1.5e-7, 5e-324, 1.7976931348623157e308,
  Infinity, -Infinity, NaN, 1e20, 999999999999999900000, 0.000001, 0.0000001, 256, 128.5, 2 ** 53, 2 ** 70];
for (let i = 0; i < 2000; i++) {
  const e = Math.floor(next() * 60) - 30;
  numbers.push((next() - 0.5) * 10 ** e);
  numbers.push(next());
}
const formatted = numbers.map((n) => ({ bits: hex(n), str: String(n) }));

// --- parseInt(s, 10) -------------------------------------------------------
const parseIntInputs = ['', '0', '-0', '+5', '  12', '\t\n 7', '  9', '　 3', '﻿4', '5abc', 'abc5', '1e3',
  '0x10', '-', '+', '- 5', '99999999999999999999999', '1'.repeat(400), '-' + '9'.repeat(30), '12.7', '٣', '007',
  '9007199254740993', '18446744073709551617', 'undefined', '1,2', '[object Object]', ' -12 ', '  6', '​8'];
const parseInts = parseIntInputs.map((s) => ({ in: s, bits: hex(parseInt(s, 10)) }));

// --- decodeURIComponent ----------------------------------------------------
const decodeInputs = ['abc', '%41', '%zz', '%', '%4', '%C3%A9', '%C3', '%C3%28', '%E6%97%A5', '%F0%9F%98%80', '%ED%A0%80',
  '%C0%AF', '%F4%90%80%80', '%e6%97%a5', 'a%20b', '%2B+', '%00', '%FF', '%80', '%E6%97', 'é%41', '%F0%9F%98'];
const decodes = decodeInputs.map((s) => {
  try {
    return { in: s, ok: true, out: decodeURIComponent(s) };
  } catch {
    return { in: s, ok: false };
  }
});

// --- encodeurl -------------------------------------------------------------
const encodeInputs = ['https://blobcdn.com/a b', '/%zz', '/%4', '/%41', '/%', '/a%2', '/<>"`{}|\\^', '/é日本', '/%[x',
  '/%A[', "/!$&'()*+,;=:@", '/?q=1&r=[2]', '/%%41', '/~_.-', '/\u007f'];
const encodes = encodeInputs.map((s) => ({ in: s, out: encodeUrl(s) }));

// --- qs.parse as configured by Express ("extended") --------------------------
const queryInputs = ['', 'seed=1', 'seed=1&seed=2', 'seed[]=1', 'seed[]=1&seed[]=2', 'seed[a]=1', 'seed[0]=a&seed[1]=b',
  'seed[1]=b&seed[0]=a', 'seed[5]=x', 'seed[21]=x', 'seed[20]=x', '[seed]=x', 'seed', 'seed=', '&&seed=a&&', 'seed=a+b',
  'seed=%ZZ', 'seed=%C3', 'seed=%C3%A9', 'fill=a&fill=b', 'fill[]=a&fill[]=b', 'fill[a]=b', 'fill=a&fill[b]=c',
  'fill[b]=c&fill=a', 'fill[]=&fill[]=x', 'fill=&fill=', 'seed%5B%5D=1', 'seed%5ba%5d=1', 'seed[a][b][c][d][e][f][g]=1',
  'seed[[a]]=1', 'seed]=1', 'seed[=1', 'size=1&size[]=2', 'size[]=1&size=2', 'size[0]=1&size[0]=2', 'size[0][a]=1',
  'size[a]=1&size[]=2', 'seed=a=b', 'seed[]]=x', 'a[]=1&a[]=2&a[]=3', '__proto__=1&seed=2', 'seed[__proto__]=1',
  'constructor=1', 'seed[0]=a&seed[2]=c', 'seed[0][x]=a&seed[0][y]=b', 'seed=1;fill=2', 'fill=%23ff0000',
  Array.from({ length: 25 }, (_, i) => `seed[]=${i}`).join('&'), Array.from({ length: 1005 }, (_, i) => `x${i}=1`).join('&') + '&seed=late'];
const keys = ['seed', 'extraPoints', 'randomness', 'size', 'fill', 'stroke', 'strokeWidth', 'a', 'x0'];
const describe = (v) => {
  if (v === undefined) return { type: 'undefined' };
  if (typeof v === 'string') return { type: 'string', str: v };
  return { type: Array.isArray(v) ? 'array' : 'object', str: String(v) };
};
const queries = queryInputs.map((q) => {
  const parsed = qs.parse(q, { allowPrototypes: true });
  const values = {};
  for (const k of keys) values[k] = describe(Object.prototype.hasOwnProperty.call(parsed, k) ? parsed[k] : undefined);
  return { in: q, values };
});

// --- randomColor() ---------------------------------------------------------
const randoms = [];
for (let i = 0; i < 3 * 500; i++) randoms.push(next());
randoms.push(0, 0, 0, 0.381966011250105, 0.381966011250105, 0.381966011250105, 0.999999999, 0.999999999, 0.999999999);
let ri = 0;
const realRandom = Math.random;
Math.random = () => randoms[ri++];
const colors = [];
while (ri < randoms.length) colors.push(randomColor());
Math.random = realRandom;

// --- blobs2.svg ------------------------------------------------------------
const blobCases = [];
const seeds = ['1', 'a', 'x', '', 'hello world', 'é', '日本', '😀', 'a\tb', '0.123456789', 'seed'.repeat(50), '[object Object]'];
for (const seed of seeds) blobCases.push({ seed, extraPoints: 4, randomness: 6, size: 256, fill: '#ec576b', stroke: 'none', strokeWidth: 0 });
for (let i = 0; i < 300; i++) {
  blobCases.push({
    seed: String(next()),
    extraPoints: Math.floor(next() * 25),
    randomness: Math.floor(next() * 120),
    size: [0, 1, 7, 64, 256, 333, 512, 1000, 4096][Math.floor(next() * 9)],
    fill: '#' + Math.floor(next() * 0xffffff).toString(16),
    stroke: next() < 0.5 ? 'none' : '#000',
    strokeWidth: Math.floor(next() * 10),
  });
}
blobCases.push({ seed: 'big', extraPoints: 0, randomness: 6, size: 1e23, fill: '#fff', stroke: 'none', strokeWidth: 0 });
blobCases.push({ seed: 'inf', extraPoints: 2, randomness: 6, size: Infinity, fill: '#fff', stroke: 'none', strokeWidth: 0 });
blobCases.push({ seed: 'rinf', extraPoints: 2, randomness: Infinity, size: 100, fill: '#fff', stroke: 'none', strokeWidth: -0 });
blobCases.push({ seed: 'neg', extraPoints: -0, randomness: 0, size: 10, fill: '#fff', stroke: '#a,b', strokeWidth: -5 });
const blobOut = blobCases.map((c) => ({
  ...c,
  size: String(c.size),
  randomness: String(c.randomness),
  svg: blobs2.svg(
    { seed: c.seed, extraPoints: c.extraPoints, randomness: c.randomness, size: c.size },
    { fill: c.fill, stroke: c.stroke, strokeWidth: c.strokeWidth },
  ),
}));

fs.writeFileSync(
  path.join(out, 'units.json'),
  JSON.stringify({ formatted, parseInts, decodes, encodes, queries, randoms, colors, blobs: blobOut }, null, 1) + '\n',
);
console.log('wrote libm.txt and units.json');
