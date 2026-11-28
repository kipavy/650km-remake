#!/usr/bin/env node
// Visual review aid (plan 5, Task 7): screenshots each page of cmd/pagediff/pages.yaml on a local instance and on
// its capture of the retro, then writes docs/screenshots/relecture-<date>/index.html with the pairs side by side and
// a difference layer (CSS mix-blend-mode: difference). No automatic pixel comparison: a human reviews the pairs.
//
// Procedure: docs/relecture-visuelle.md. Run from the repository root with the node of deploy/joueur:
//   NODE_PATH=deploy/joueur/node_modules node scripts/relecture.mjs --base http://127.0.0.1:8650 \
//     --executable /usr/bin/chromium            # or --cdp http://127.0.0.1:9333 (a browser of your own, not the joueur's)
//
// The captures are served by a small local server; every request to another origin is blocked, so the review never
// reaches the real game.
import { createRequire } from 'node:module';
import { createServer } from 'node:http';
import { mkdirSync, readFileSync, writeFileSync, existsSync, statSync } from 'node:fs';
import { join, extname, normalize, resolve } from 'node:path';

const require = createRequire(join(process.cwd(), 'deploy/joueur/package.json'));
const { chromium } = require('playwright-core');

const args = Object.fromEntries(process.argv.slice(2).reduce((acc, a, i, all) => {
  if (a.startsWith('--')) acc.push([a.slice(2), all[i + 1] && !all[i + 1].startsWith('--') ? all[i + 1] : 'true']);
  return acc;
}, []));
const base = (args.base || 'http://127.0.0.1:8650').replace(/\/$/, '');
const login = args.login || 'Relecture';
const password = args.password || 'relecture';
const today = new Date().toISOString().slice(0, 10);
const out = args.out || `docs/screenshots/relecture-${today}`;
const root = process.cwd();

// pages.yaml, read without a YAML library: the "pages:" list of name / path / capture.
function readPages(file) {
  const pages = [];
  let inPages = false, cur = null;
  for (const line of readFileSync(file, 'utf8').split('\n')) {
    if (/^pages:/.test(line)) { inPages = true; continue; }
    if (!inPages) continue;
    let m;
    if ((m = line.match(/^\s*-\s*name:\s*(\S+)/))) { cur = { name: m[1] }; pages.push(cur); continue; }
    if (cur && (m = line.match(/^\s+(path|capture|state):\s*(\S+)/))) cur[m[1]] = m[2];
  }
  return pages;
}

const types = { '.html': 'text/html; charset=iso-8859-15', '.css': 'text/css', '.js': 'text/javascript', '.png': 'image/png',
  '.gif': 'image/gif', '.jpg': 'image/jpeg', '.swf': 'application/x-shockwave-flash', '.wasm': 'application/wasm' };

// The capture server: /capture/<path under the repository> for the pages, /<anything else> from assets/.
function serveCaptures() {
  const server = createServer((req, res) => {
    const url = decodeURIComponent(new URL(req.url, 'http://x').pathname);
    const rel = url.startsWith('/capture/') ? url.slice('/capture/'.length) : join('assets', url);
    const file = resolve(root, normalize(rel));
    if (!file.startsWith(root + '/') || !existsSync(file) || !statSync(file).isFile()) { res.writeHead(404); res.end(); return; }
    res.writeHead(200, { 'Content-Type': types[extname(file)] || 'application/octet-stream' });
    res.end(readFileSync(file));
  });
  return new Promise((ok) => server.listen(0, '127.0.0.1', () => ok(server)));
}

async function main() {
  const pages = readPages('cmd/pagediff/pages.yaml');
  const server = await serveCaptures();
  const capBase = `http://127.0.0.1:${server.address().port}`;
  const browser = args.cdp ? await chromium.connectOverCDP(args.cdp) : await chromium.launch({ executablePath: args.executable });
  const context = await browser.newContext({ viewport: { width: 1280, height: 1024 } });
  const allowed = [new URL(base).origin, capBase];
  await context.route('**/*', (route) => {
    const u = new URL(route.request().url());
    if (allowed.includes(u.origin)) return route.continue();
    // absolute URLs of the retro site: their path is served from assets/; anything else is blocked
    if (u.hostname.endsWith('nemopointisland.com')) return route.continue({ url: capBase + u.pathname });
    return route.abort();
  });
  const page = await context.newPage();
  await page.goto(`${base}/public/accueil.html`);
  await page.fill('input[name="j_username"]', login);
  await page.fill('input[name="j_password"]', password);
  await Promise.all([page.waitForNavigation(), page.press('input[name="j_password"]', 'Enter')]);
  mkdirSync(out, { recursive: true });
  const rows = [];
  for (const p of pages) {
    const ours = `${p.name}-remake.png`, cap = `${p.name}-capture.png`;
    await page.goto(base + p.path, { waitUntil: 'load' });
    await page.screenshot({ path: join(out, ours), fullPage: false });
    await page.goto(`${capBase}/capture/${p.capture}`, { waitUntil: 'load' });
    await page.screenshot({ path: join(out, cap), fullPage: false });
    rows.push({ ...p, ours, cap });
    console.log(`${p.name}: ok`);
  }
  writeFileSync(join(out, 'index.html'), indexHTML(rows));
  console.log(`${out}/index.html`);
  await browser.close();
  server.close();
}

const esc = (s) => String(s).replace(/[&<>"]/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c]));

function indexHTML(rows) {
  return `<!doctype html><meta charset="utf-8"><title>Relecture visuelle ${today}</title>
<style>body{font-family:sans-serif;margin:16px}section{margin-bottom:40px}.pair{display:flex;gap:8px}
figure{margin:0}img{width:640px;border:1px solid #999}.diff{position:relative;width:640px;height:512px}
.diff img{position:absolute;left:0;top:0}.diff img+img{mix-blend-mode:difference}</style>
<h1>Relecture visuelle du ${today}</h1><p>Remake à gauche, capture du rétro au milieu, différence à droite (le noir est identique).
Grille de relecture : docs/relecture-visuelle.md.</p>
${rows.map((r) => `<section><h2>${esc(r.name)} <code>${esc(r.path)}</code></h2><div class="pair">
<figure><img src="${esc(r.ours)}"><figcaption>remake</figcaption></figure>
<figure><img src="${esc(r.cap)}"><figcaption>capture</figcaption></figure>
<figure class="diff"><img src="${esc(r.ours)}"><img src="${esc(r.cap)}"></figure></div></section>`).join('\n')}`;
}

main().catch((e) => { console.error(e); process.exit(1); });
