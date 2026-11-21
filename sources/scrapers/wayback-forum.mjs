// Fetch the archived 650km SMF forum from the Wayback Machine (raw captures, id_ mode).
// Usage: node wayback-forum.mjs <cdxFile> <outDir>
// Resumable: existing files are skipped. ~1 req/s with backoff on 429/5xx.
import { readFile, writeFile, mkdir, access, appendFile } from 'node:fs/promises';
import path from 'node:path';

const [cdxFile, outDir] = process.argv.slice(2).map((p) => path.resolve(p));
const KEEP_ACTIONS = /action=(printpage|dlattach)/;
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

const lines = (await readFile(cdxFile, 'utf8')).trim().split('\n');
const byKey = new Map();
for (const l of lines) {
  const [url, mime, status, ts] = l.split(' ');
  if (/action=/.test(url) && !KEEP_ACTIONS.test(url)) continue;
  const norm = url.replace(/^https?:\/\//, '').replace(/:80\//, '/').replace(/[?&;]PHPSESSID=[0-9a-f]+/i, '').replace(/#.*/, '');
  if (!byKey.has(norm)) byKey.set(norm, { url, ts, mime });
}
const jobs = [...byKey.entries()].sort(([a], [b]) => {
  // printpage (whole topic on one page) first, then topic starts, then the rest
  const rank = (k) => (/printpage/.test(k) ? 0 : /topic=\d+\.\d+$/.test(k) ? 1 : 2);
  return rank(a) - rank(b) || a.localeCompare(b);
});
await mkdir(outDir, { recursive: true });
const index = path.join(outDir, '_index.tsv');
const fails = path.join(outDir, '_failures.tsv');
console.log(`${jobs.length} captures to fetch`);

const fname = (norm) => norm.replace(/^forum\.650km\.com\/?/, '').replace(/^index\.php\??/, '').replace(/[^\w.=-]+/g, '_').slice(0, 150) || 'index';
let done = 0, delay = 1000;
for (const [norm, { url, ts, mime }] of jobs) {
  done++;
  const ext = /dlattach/.test(norm) ? '.bin' : '.html';
  const file = path.join(outDir, fname(norm) + ext);
  try { await access(file); continue; } catch {}
  let ok = false;
  for (let attempt = 0; attempt < 6 && !ok; attempt++) {
    try {
      const r = await fetch(`https://web.archive.org/web/${ts}id_/${url}`, { headers: { 'User-Agent': '650km-preservation-archive/1.0 (personal, non-commercial)' } });
      if (r.status === 429 || r.status >= 500) { delay = Math.min(delay * 2, 60000); console.warn(`${r.status}, backoff ${delay}ms`); await sleep(delay); continue; }
      const buf = Buffer.from(await r.arrayBuffer());
      if (!r.ok) { await appendFile(fails, `${r.status}\t${url}\t${ts}\n`); ok = true; break; }
      await writeFile(file, buf);
      await appendFile(index, `${path.basename(file)}\t${ts}\t${r.headers.get('content-type') ?? mime}\t${url}\n`);
      ok = true; delay = Math.max(1000, delay * 0.8);
    } catch (e) { await sleep(5000 * (attempt + 1)); }
  }
  if (!ok) await appendFile(fails, `ERR\t${url}\t${ts}\n`);
  if (done % 100 === 0) console.log(`${done}/${jobs.length}`);
  await sleep(delay);
}
console.log('done');
