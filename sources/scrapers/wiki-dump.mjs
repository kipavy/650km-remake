// Dump of the 650km Fandom wiki via the MediaWiki API: wikitext of every page (all namespaces),
// rendered HTML of articles (ns 0), and every uploaded file at original resolution.
// Usage: node wiki-dump.mjs <outDir>
import { mkdir, writeFile, appendFile, access } from 'node:fs/promises';
import path from 'node:path';

const API = 'https://650km.fandom.com/api.php';
const OUT = path.resolve(process.argv[2] ?? 'wiki');
const UA = { 'User-Agent': '650km-preservation-archive/1.0 (personal, non-commercial)' };
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const safe = (t) => t.replace(/[<>:"/\\|?*\x00-\x1f]/g, '_').slice(0, 180);

async function api(params, tries = 5) {
  const qs = new URLSearchParams({ format: 'json', formatversion: '2', ...params });
  for (let i = 0; i < tries; i++) {
    try {
      const r = await fetch(`${API}?${qs}`, { headers: UA });
      if (r.ok) return await r.json();
      console.warn(`api ${r.status}, retry`);
    } catch (e) { console.warn(`api error ${e.message}, retry`); }
    await sleep(2000 * (i + 1));
  }
  throw new Error(`api failed: ${qs}`);
}

await mkdir(OUT, { recursive: true });
const si = await api({ action: 'query', meta: 'siteinfo', siprop: 'general|namespaces|statistics' });
await writeFile(path.join(OUT, 'siteinfo.json'), JSON.stringify(si, null, 2));
const namespaces = Object.values(si.query.namespaces).filter((n) => n.id >= 0);

// 1. Titles
const titles = [];
for (const ns of namespaces) {
  let cont = {};
  do {
    const r = await api({ action: 'query', list: 'allpages', apnamespace: ns.id, aplimit: 'max', ...cont });
    for (const p of r.query.allpages) titles.push({ ...p, nsName: ns.name || 'Main' });
    cont = r.continue ?? null;
    await sleep(200);
  } while (cont);
}
await writeFile(path.join(OUT, 'titles.json'), JSON.stringify(titles, null, 2));
console.log(`${titles.length} titles`);

// 2. Wikitext (50 per request)
for (let i = 0; i < titles.length; i += 50) {
  const batch = titles.slice(i, i + 50);
  const r = await api({ action: 'query', prop: 'revisions|categories|info', rvprop: 'content|timestamp|user|ids', rvslots: 'main', cllimit: 'max', pageids: batch.map((b) => b.pageid).join('|') });
  for (const p of r.query.pages) {
    const ns = titles.find((t) => t.pageid === p.pageid)?.nsName ?? 'ns' + p.ns;
    const dir = path.join(OUT, 'pages', safe(ns));
    await mkdir(dir, { recursive: true });
    const rev = p.revisions?.[0];
    await writeFile(path.join(dir, safe(p.title) + '.wiki'), rev?.slots?.main?.content ?? '');
    await writeFile(path.join(dir, safe(p.title) + '.meta.json'), JSON.stringify({ pageid: p.pageid, ns: p.ns, title: p.title, timestamp: rev?.timestamp, revid: rev?.revid, user: rev?.user, categories: (p.categories ?? []).map((c) => c.title), redirect: !!p.redirect }, null, 2));
  }
  console.log(`wikitext ${Math.min(i + 50, titles.length)}/${titles.length}`);
  await sleep(300);
}

// 3. Rendered HTML of articles
const htmlDir = path.join(OUT, 'html');
await mkdir(htmlDir, { recursive: true });
for (const t of titles.filter((t) => t.ns === 0)) {
  try {
    const r = await api({ action: 'parse', pageid: t.pageid, prop: 'text|displaytitle', disablelimitreport: '1' });
    await writeFile(path.join(htmlDir, safe(t.title) + '.html'), `<!doctype html><meta charset="utf-8"><title>${t.title}</title>\n${r.parse.text}`);
  } catch (e) { console.warn(`parse failed ${t.title}: ${e.message}`); }
  await sleep(250);
}
console.log('html done');

// 4. Files
const imgDir = path.join(OUT, 'images');
await mkdir(imgDir, { recursive: true });
const images = [];
let cont = {};
do {
  const r = await api({ action: 'query', list: 'allimages', ailimit: 'max', aiprop: 'url|size|sha1|mime|timestamp|user', ...cont });
  images.push(...r.query.allimages);
  cont = r.continue ?? null;
  await sleep(200);
} while (cont);
await writeFile(path.join(OUT, 'images.json'), JSON.stringify(images, null, 2));
console.log(`${images.length} files`);
const failLog = path.join(OUT, 'images-failures.txt');
let k = 0;
for (const im of images) {
  const file = path.join(imgDir, safe(im.name));
  k++;
  try { await access(file); continue; } catch {}
  try {
    const r = await fetch(im.url, { headers: UA });
    if (!r.ok) throw new Error(String(r.status));
    await writeFile(file, Buffer.from(await r.arrayBuffer()));
  } catch (e) { await appendFile(failLog, `${im.name}\t${im.url}\t${e.message}\n`); }
  if (k % 100 === 0) console.log(`files ${k}/${images.length}`);
  await sleep(150);
}
console.log('all done');
