// Read-only capture of 650km rétro pages from the owner's logged-in browser tab.
// Paste/execute in a tab on https://650km.nemopointisland.com/jeu/jouer.html.
//
//   await capture650.survey()            // step 1: classify links/forms of the current page, fetch nothing
//   await capture650.run({ allow, deny }) // step 2: GET only allowed pages + their assets, build a zip, download it
//
// Safety rules: never submits a form, never follows a link whose URL matches DENY, only GET,
// same-origin only, one request at a time with a delay, hard page cap.
(() => {
  const ORIGIN = location.origin;
  const DENY = /logout|deconnex|j_acegi|j_security|action|deplac|ramass|cueill|couper|chasser|pecher|poser|relever|boire|manger|laver|baign|install|sieste|fabriqu|equip|utilis|jeter|vendre|achet|troc|envoy|supprim|effac|accept|refus|valider|confirm|niveau|aptitude.*\?|ajout|invite|patreon|lier|paiement|boutique.*\?|\.do(\?|$)/i;
  const ASSET = /\.(png|jpe?g|gif|webp|svg|swf|css|js|mp3|wav|ogg|xml|ico|woff2?|ttf)(\?|$)/i;
  const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
  const abs = (u, base) => { try { const x = new URL(u, base); x.hash = ''; return x.href; } catch { return null; } };

  function linksOf(doc, base) {
    const out = { pages: new Set(), assets: new Set(), forms: [] };
    doc.querySelectorAll('a[href], area[href]').forEach((a) => {
      const u = abs(a.getAttribute('href'), base);
      if (u && u.startsWith(ORIGIN) && !/^javascript:/i.test(a.getAttribute('href'))) out.pages.add(u);
    });
    doc.querySelectorAll('[src], link[href], object[data], param[name=movie][value], embed[src]').forEach((el) => {
      const v = el.getAttribute('src') || el.getAttribute('data') || el.getAttribute('value') || el.getAttribute('href');
      const u = v && abs(v, base);
      if (u && u.startsWith(ORIGIN)) out.assets.add(u);
    });
    doc.querySelectorAll('[style]').forEach((el) => {
      for (const m of el.getAttribute('style').matchAll(/url\(['"]?([^'")]+)/g)) { const u = abs(m[1], base); if (u && u.startsWith(ORIGIN)) out.assets.add(u); }
    });
    doc.querySelectorAll('form').forEach((f) => {
      out.forms.push({ method: (f.getAttribute('method') || 'GET').toUpperCase(), action: abs(f.getAttribute('action') || base, base),
        fields: [...f.elements].filter((e) => e.name).map((e) => `${e.name}=${e.type}${e.type === 'hidden' ? ':' + e.value : ''}`) });
    });
    return out;
  }

  function classify(urls) {
    const page = [], denied = [], asset = [];
    for (const u of urls) (ASSET.test(u) ? asset : DENY.test(u) || new URL(u).search ? denied : page).push(u);
    return { page: page.sort(), denied: denied.sort(), asset: asset.sort() };
  }

  async function survey() {
    const l = linksOf(document, location.href);
    const c = classify([...l.pages]);
    const report = { url: location.href, pagesToRead: c.page, neverFollowed: c.denied, forms: l.forms, assets: l.assets.size };
    console.log(JSON.stringify(report, null, 2));
    return report;
  }

  // Minimal store-only ZIP with UTF-8 names.
  function zip(files) {
    const T = new Uint32Array(256); for (let n = 0; n < 256; n++) { let c = n; for (let k = 0; k < 8; k++) c = c & 1 ? 0xEDB88320 ^ (c >>> 1) : c >>> 1; T[n] = c >>> 0; }
    const crc = (d) => { let c = 0xFFFFFFFF; for (let k = 0; k < d.length; k++) c = T[(c ^ d[k]) & 255] ^ (c >>> 8); return (c ^ 0xFFFFFFFF) >>> 0; };
    const enc = new TextEncoder(); const parts = [], central = []; let off = 0;
    for (const f of files) {
      const nm = enc.encode(f.name), c = crc(f.data), n = f.data.length;
      const lh = new DataView(new ArrayBuffer(30));
      lh.setUint32(0, 0x04034b50, true); lh.setUint16(4, 20, true); lh.setUint16(6, 0x0800, true);
      lh.setUint32(14, c, true); lh.setUint32(18, n, true); lh.setUint32(22, n, true); lh.setUint16(26, nm.length, true);
      parts.push(lh.buffer, nm, f.data);
      const ch = new DataView(new ArrayBuffer(46));
      ch.setUint32(0, 0x02014b50, true); ch.setUint16(4, 20, true); ch.setUint16(6, 20, true); ch.setUint16(8, 0x0800, true);
      ch.setUint32(16, c, true); ch.setUint32(20, n, true); ch.setUint32(24, n, true); ch.setUint16(28, nm.length, true); ch.setUint32(42, off, true);
      central.push(ch.buffer, nm); off += 30 + nm.length + n;
    }
    const cs = central.reduce((s, p) => s + (p.byteLength ?? p.length), 0);
    const end = new DataView(new ArrayBuffer(22));
    end.setUint32(0, 0x06054b50, true); end.setUint16(8, files.length, true); end.setUint16(10, files.length, true); end.setUint32(12, cs, true); end.setUint32(16, off, true);
    return new Blob([...parts, ...central, end.buffer], { type: 'application/zip' });
  }

  const pathOf = (u) => {
    const x = new URL(u);
    let p = x.pathname.replace(/^\//, '');
    if (p === '' || p.endsWith('/')) p += 'index.html';
    return p + (x.search ? '__' + x.search.slice(1).replace(/[^\w.=-]+/g, '_') : '');
  };

  // allow: extra page URLs (absolute or relative) explicitly approved; deny: extra regex.
  // upload: base URL of capture-receiver.mjs (e.g. 'http://127.0.0.1:8765'); the zip is posted there
  // instead of needing a manual download (Chrome asks once for local-network access).
  async function run({ allow = [], deny = null, maxPages = 200, delay = 600, name = 'capture-650km-retro', upload = null } = {}) {
    const state = (window.capture650.state = { pages: 0, assets: 0, skipped: [], errors: [], done: false });
    const files = [], seenAssets = new Set(), manifest = [];
    const queue = [location.href, ...allow.map((u) => abs(u, location.href))].filter(Boolean);
    const seen = new Set();
    while (queue.length && state.pages < maxPages) {
      const u = queue.shift(); if (seen.has(u)) continue; seen.add(u);
      if (u !== location.href && (DENY.test(u) || (deny && deny.test(u)) || (new URL(u).search && !allow.includes(u)))) { state.skipped.push(u); continue; }
      let html;
      try {
        const r = await fetch(u, { credentials: 'include', redirect: 'manual' });
        if (r.type === 'opaqueredirect' || r.status >= 300) { state.errors.push(`${r.status} ${u}`); continue; }
        const buf = new Uint8Array(await r.arrayBuffer());
        files.push({ name: 'pages/' + pathOf(u), data: buf });
        manifest.push(`page\t${r.status}\t${r.headers.get('content-type')}\t${u}`);
        html = new TextDecoder(/8859|latin/i.test(r.headers.get('content-type') || '') ? 'iso-8859-15' : 'utf-8').decode(buf);
      } catch (e) { state.errors.push(`${e.message} ${u}`); continue; }
      state.pages++;
      const doc = new DOMParser().parseFromString(html, 'text/html');
      const l = linksOf(doc, u);
      files.push({ name: 'forms/' + pathOf(u) + '.json', data: new TextEncoder().encode(JSON.stringify(l.forms, null, 2)) });
      for (const p of l.pages) if (!seen.has(p) && !ASSET.test(p)) queue.push(p); else if (ASSET.test(p)) l.assets.add(p);
      for (const a of l.assets) {
        if (seenAssets.has(a)) continue; seenAssets.add(a);
        try {
          const r = await fetch(a, { credentials: 'include' });
          if (!r.ok) { state.errors.push(`${r.status} ${a}`); continue; }
          files.push({ name: 'assets/' + pathOf(a), data: new Uint8Array(await r.arrayBuffer()) });
          manifest.push(`asset\t${r.status}\t${r.headers.get('content-type')}\t${a}`); state.assets++;
        } catch (e) { state.errors.push(`${e.message} ${a}`); }
        await sleep(100);
      }
      await sleep(delay);
    }
    manifest.push(...state.skipped.map((s) => `skipped\t-\t-\t${s}`), ...state.errors.map((e) => `error\t-\t-\t${e}`));
    files.push({ name: '_manifest.tsv', data: new TextEncoder().encode(manifest.join('\n') + '\n') });
    window.capture650.blob = zip(files);
    const filename = `${name}-${new Date().toISOString().slice(0, 16).replace(/[:T]/g, '-')}.zip`;
    if (upload) {
      try {
        const r = await fetch(`${upload}/upload?name=${encodeURIComponent(filename)}`, { method: 'POST', body: window.capture650.blob, headers: { 'Content-Type': 'application/zip' } });
        state.uploaded = r.ok ? filename : `HTTP ${r.status}`;
      } catch (e) { state.uploaded = `erreur: ${e.message}`; }
    }
    if (!upload || !String(state.uploaded).endsWith('.zip')) showDownloadButton(window.capture650.blob, filename);
    state.done = true; return state;
  }

  // Browsers block script-initiated downloads; a real click on this button is a user gesture.
  function showDownloadButton(blob, filename) {
    document.getElementById('capture650-dl')?.remove();
    const a = document.createElement('a');
    a.id = 'capture650-dl'; a.href = URL.createObjectURL(blob); a.download = filename;
    a.textContent = `Télécharger la capture (${(blob.size / 1e6).toFixed(1)} Mo)`;
    a.style.cssText = 'position:fixed;top:12px;left:50%;transform:translateX(-50%);z-index:2147483647;padding:14px 22px;background:#c8912c;color:#fff;font:bold 16px sans-serif;border-radius:8px;box-shadow:0 4px 16px rgba(0,0,0,.4);text-decoration:none';
    a.addEventListener('click', () => setTimeout(() => a.remove(), 500));
    document.body.appendChild(a);
  }

  window.capture650 = { survey, run, DENY };
  return 'capture650 ready';
})();
