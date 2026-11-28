// Local receiver for capture zips posted by capture-retro.js from the owner's browser tab,
// so captures land on disk without Chrome's download prompt.
// Usage: node capture-receiver.mjs <outDir> [port=8765]
// Only listens on 127.0.0.1; accepts POST /upload?name=<file>.zip from the 650km rétro origin.
import http from 'node:http';
import { existsSync, mkdirSync, writeFileSync } from 'node:fs';
import path from 'node:path';

const outDir = path.resolve(process.argv[2] ?? 'incoming');
const port = Number(process.argv[3] ?? 8765);
const ORIGIN = 'https://650km.nemopointisland.com';
mkdirSync(outDir, { recursive: true });

const cors = {
  'Access-Control-Allow-Origin': ORIGIN,
  'Access-Control-Allow-Methods': 'POST, OPTIONS',
  'Access-Control-Allow-Headers': 'Content-Type',
  'Access-Control-Allow-Private-Network': 'true',
};

http.createServer((req, res) => {
  // the capture script always sends Origin (cross-origin fetch); a missing one is refused too
  if (req.headers.origin !== ORIGIN) { res.writeHead(403); return res.end(); }
  if (req.method === 'OPTIONS') { res.writeHead(204, cors); return res.end(); }
  const url = new URL(req.url, 'http://127.0.0.1');
  if (req.method !== 'POST' || url.pathname !== '/upload') { res.writeHead(404, cors); return res.end(); }
  const name = path.basename(url.searchParams.get('name') || `capture-${Date.now()}.zip`).replace(/[^\w.-]+/g, '_');
  if (!name.endsWith('.zip')) { res.writeHead(400, cors); return res.end('zip only'); }
  const chunks = []; let size = 0;
  req.on('data', (c) => { size += c.length; if (size > 200e6) req.destroy(); else chunks.push(c); });
  req.on('end', () => {
    // never overwrite an earlier capture: name.zip, then name-1.zip, name-2.zip...
    let file = path.join(outDir, name);
    for (let i = 1; existsSync(file); i++) file = path.join(outDir, name.replace(/\.zip$/, `-${i}.zip`));
    try {
      writeFileSync(file, Buffer.concat(chunks), { flag: 'wx' });
    } catch (e) {
      console.error(`write ${file}: ${e.message}`);
      res.writeHead(500, cors); return res.end('write failed');
    }
    console.log(`saved ${file} (${size} bytes)`);
    res.writeHead(200, cors); res.end('ok');
  });
}).listen(port, '127.0.0.1', () => console.log(`capture receiver on http://127.0.0.1:${port} → ${outDir}`));
