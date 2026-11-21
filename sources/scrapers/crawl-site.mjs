// Polite mirror of the public part of 650km rétro (with creator's permission, for preservation).
// Usage: node crawl-site.mjs <outDir> [cookie]
import { mkdir, writeFile, appendFile } from 'node:fs/promises';
import { inflateSync } from 'node:zlib';
import path from 'node:path';

const HOST = '650km.nemopointisland.com';
const ORIGIN = `https://${HOST}`;
const OUT = path.resolve(process.argv[2] ?? 'site');
const COOKIE = process.argv[3] ?? '';
const DELAY = 300;
const SKIP = /j_security_check|logout|deconnexion|\/action\/|\.do(\?|$)/i;

const seeds = [
  '/public/accueil.html', '/public/inscription.html', '/public/reglement.html',
  '/public/confidentialite.html', '/rss/news.rss', '/favicon.ico',
  '/ruffle/ruffle.js?v=3', '/javascript/infobulle.js',
];
const seen = new Set();
const queue = [];
const external = new Set();
const failures = [];
const enqueue = (u) => {
  let url;
  try { url = new URL(u, ORIGIN); } catch { return; }
  if (!/^https?:$/.test(url.protocol)) return;
  url.hash = '';
  if (url.host !== HOST) { external.add(url.href); return; }
  url.protocol = 'https:';
  if (SKIP.test(url.pathname)) return;
  const key = url.pathname + url.search;
  if (seen.has(key)) return;
  seen.add(key); queue.push(key);
};
seeds.forEach(enqueue);

const ASSET_EXT = /\.(swf|png|jpe?g|gif|webp|svg|mp3|wav|ogg|xml|txt|css|js|wasm|html?|ico|json|flv|ttf|otf|woff2?)$/i;

function extractText(text, base) {
  const urls = [];
  const re = /(?:src|href|data|value|action|background)\s*=\s*["']([^"']+)["']|url\(\s*['"]?([^'")]+)['"]?\s*\)|["']((?:https?:\/\/[^"'\s]+|\/[^"'\s]+)\.(?:swf|png|jpe?g|gif|webp|svg|mp3|wav|ogg|xml|css|js|wasm|html?|ico|json|flv))["']/gi;
  for (const m of text.matchAll(re)) {
    const v = (m[1] ?? m[2] ?? m[3]).replace(/&amp;/g, '&').trim();
    if (!v || v.startsWith('javascript:') || v.startsWith('mailto:') || v.startsWith('#') || v.startsWith('data:')) continue;
    if (m[1] && /^[a-z]+$/i.test(v)) continue; // plain param values
    urls.push(new URL(v, base).href);
  }
  return urls;
}

function swfStrings(buf) {
  let body;
  const sig = buf.subarray(0, 3).toString('latin1');
  if (sig === 'FWS') body = buf.subarray(8);
  else if (sig === 'CWS') { try { body = inflateSync(buf.subarray(8)); } catch { return []; } }
  else return []; // ZWS (LZMA) not handled here
  const s = body.toString('latin1');
  const out = [];
  for (const m of s.matchAll(/[\x20-\x7e]{4,}/g)) if (ASSET_EXT.test(m[0]) || /^\/?(media|public|jeu|game|swf|images)\//.test(m[0])) out.push(m[0]);
  return out;
}

function localPath(key) {
  const u = new URL(key, ORIGIN);
  let p = decodeURIComponent(u.pathname);
  if (p.endsWith('/')) p += 'index.html';
  if (u.search) {
    const q = u.search.slice(1).replace(/[^\w.=-]+/g, '_');
    const ext = path.extname(p);
    p = p.slice(0, p.length - ext.length) + '__' + q + ext;
  }
  return path.join(OUT, ...p.split('/').filter(Boolean));
}

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const manifest = path.join(OUT, '_manifest.tsv');
await mkdir(OUT, { recursive: true });
await writeFile(manifest, 'status\tbytes\tcontent-type\turl\n');

let n = 0;
while (queue.length) {
  const key = queue.shift();
  const url = ORIGIN + key;
  let res;
  try {
    res = await fetch(url, { headers: { 'User-Agent': 'Mozilla/5.0 (650km preservation archive)', ...(COOKIE ? { Cookie: COOKIE } : {}) }, redirect: 'follow' });
  } catch (e) { failures.push(`${url}\t${e.message}`); await sleep(DELAY); continue; }
  const buf = Buffer.from(await res.arrayBuffer());
  const ct = res.headers.get('content-type') ?? '';
  await appendFile(manifest, `${res.status}\t${buf.length}\t${ct}\t${url}\n`);
  if (res.ok) {
    const file = localPath(key);
    await mkdir(path.dirname(file), { recursive: true });
    await writeFile(file, buf);
    let found = [];
    if (/html|xml|css|javascript|rss|text/.test(ct) || /\.(html?|css|js|xml|rss)$/i.test(new URL(url).pathname)) {
      found = extractText(buf.toString('latin1'), res.url);
    } else if (/\.swf$/i.test(new URL(url).pathname) || /flash/.test(ct)) {
      found = swfStrings(buf).map((s) => { try { return new URL(s, res.url).href; } catch { return null; } }).filter(Boolean);
    }
    found.forEach(enqueue);
  } else failures.push(`${url}\t${res.status}`);
  n++;
  if (n % 25 === 0) console.log(`[${n}] queue=${queue.length} last=${key}`);
  await sleep(DELAY);
}
await writeFile(path.join(OUT, '_external-links.txt'), [...external].sort().join('\n') + '\n');
await writeFile(path.join(OUT, '_failures.tsv'), failures.join('\n') + '\n');
console.log(`done: ${n} fetched, ${failures.length} failures, ${external.size} external links`);
