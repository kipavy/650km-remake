// 650km rétro: spaced, human-paced play sessions on the owner's account + capture of everything seen.
// Driven by /data/plan.json (hot-reloaded each cycle). Writes:
//   /data/status.json   last state read (energy, gauges, position, actions, objectives)
//   /data/log.jsonl     one line per action with the game's result text
//   /data/raw/*.jsonl   raw responses of action/objective endpoints
//   /data/pages/        page snapshots whenever the jouer page signature changes, and crawl results
// Plan format: see plan.example.json.
import { chromium } from 'playwright-core';
import { appendFileSync, existsSync, mkdirSync, readFileSync, renameSync, writeFileSync, rmSync } from 'node:fs';
import { createHash } from 'node:crypto';

const BASE = 'https://650km.nemopointisland.com';
const D = '/data';
for (const d of ['raw', 'pages']) mkdirSync(`${D}/${d}`, { recursive: true });
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const rnd = ([a, b]) => a + Math.random() * (b - a);
const now = () => new Date().toISOString();
const log = (o) => { const l = JSON.stringify({ t: now(), ...o }); console.log(l); appendFileSync(`${D}/log.jsonl`, l + '\n'); };
const readJSON = (f, def) => { try { return JSON.parse(readFileSync(f, 'utf8')); } catch { return def; } };
const writeJSON = (f, o) => { writeFileSync(f + '.tmp', JSON.stringify(o, null, 2)); renameSync(f + '.tmp', f); };

const DEFAULT_PLAN = { enabled: false, minEnergy: 15, repeat: false, steps: [], cycleMinutes: [25, 40], actionDelaySec: [12, 30], wakeFromComa: true };

async function connect() {
  for (;;) {
    try { return await chromium.connectOverCDP('http://127.0.0.1:9222'); }
    catch (e) { console.log('CDP pas prêt:', e.message); await sleep(15000); }
  }
}

async function gamePage(browser) {
  const ctx = browser.contexts()[0];
  let page = ctx.pages().find((p) => p.url().startsWith(BASE));
  if (!page) page = await ctx.newPage();
  if (!page.__hooked) {
    page.__hooked = true;
    page.on('response', async (r) => {
      const u = r.url();
      if (!u.startsWith(BASE) || !/\/jeu\/(action|refresh_objectif|se_nourrir|utiliser|sortir_coma|fabriquer_objet|augmente_aptitude|combat)/.test(u)) return;
      try {
        const body = await r.text();
        appendFileSync(`${D}/raw/${now().slice(0, 10)}.jsonl`, JSON.stringify({ t: now(), m: r.request().method(), u: u.replace(/([?&])t=\d+/, '$1'), post: r.request().postData() || '', status: r.status(), body }) + '\n');
      } catch {}
    });
  }
  return page;
}

// Everything the page shows that matters, read in the page.
const READ = () => {
  const txt = (s) => (document.querySelector(s)?.innerText || '').replace(/\s+/g, ' ').trim();
  const neuf = document.getElementById('npi-jouer');
  if (neuf) { // interface « 2027 » (2026-12-31); same fields as below, gauges on the old scale of 160 px
    const one = (e, s) => (e.querySelector(s)?.textContent || '').replace(/\s+/g, ' ').trim();
    const DIR = { 'Nord-Ouest': 'd36', Nord: 'd37', 'Nord-Est': 'd38', Est: 'd39', Ouest: 'd40', 'Sud-Ouest': 'd41', Sud: 'd42', 'Sud-Est': 'd43' };
    const IDS = ['icone-sante', 'icone-faim', 'icone-hygiene', 'icone-soif'];
    const lieu = neuf.querySelector('.lieu'), petit = one(neuf, '.lieu small');
    return {
      url: location.pathname,
      energie: (one(neuf, '.jg.en b').match(/\d+\s*%/) || [''])[0],
      position: `${one(neuf, '.lieu').replace(petit, '').trim()} (${(petit.match(/case (\S+)/) || [])[1] || '?'})`,
      joueur: one(neuf, '.qui .nom') + ' ' + one(neuf, '.qui .sous'),
      jauges: [...neuf.querySelectorAll('.jg:not(.en)')].map((g, i) => ({ id: IDS[i], txt: one(g, '.l span').replace(/soigner$/, ''), w: `5/${(parseFloat(g.querySelector('.rp')?.style.width || '0') * 1.6).toFixed(1)}/5` })),
      actions: [...neuf.querySelectorAll('#j-actions .act')].map((a) => ({ id: a.dataset.id, nom: a.title })),
      deplacements: [...neuf.querySelectorAll('#j-vois [data-act]')].map((c) => DIR[c.title.split(' : ')[0]]).filter(Boolean),
      objectifs: { titre: (neuf.querySelector('.bas .t')?.textContent.match(/Objectifs du (niveau \d+)/) || [])[1] || '', items: [...neuf.querySelectorAll('#objectifs .o1')].map((o) => o.innerText.replace(/\s+/g, ' ').trim()) },
      resultat: neuf.querySelector('#j-res:not(.vide)')?.innerText.replace(/\s+/g, ' ').trim() || '',
      maladie: one(neuf, '.malade'),
      interface: 2027,
    };
  }
  return {
    url: location.pathname,
    energie: txt('#energie'),
    position: txt('#deplacement-texte'),
    joueur: txt('#info-joueur'),
    jauges: [...document.querySelectorAll('.petite-barre')].map((b) => ({ id: b.querySelector('[id^=icone-]')?.id, txt: b.innerText.trim(), w: [...b.querySelectorAll('img')].map((i) => i.getAttribute('width')).join('/') })),
    actions: [...document.querySelectorAll('#actions-disponibles a[id], #actions a[id]')].map((a) => ({ id: a.id, nom: a.querySelector('img')?.alt || a.title })),
    deplacements: [...document.querySelectorAll('#deplacement-fleche a[id]')].map((a) => a.id),
    objectifs: { titre: [...document.querySelectorAll('legend')].map((l) => l.textContent.trim()).find((t) => /Niveau/.test(t)) || '', items: [...document.querySelectorAll('.objectif')].map((o) => ((o.querySelector('img')?.alt || '') + ' ' + o.innerText).trim()) },
    resultat: txt('#resultat'),
    maladie: txt('#maladie'),
  };
};

async function load(page) {
  await page.goto(`${BASE}/jeu/jouer.html`, { waitUntil: 'domcontentloaded', timeout: 60000 });
  await sleep(2500);
  return page.evaluate(READ);
}

const pct = (s) => parseInt(String(s).replace(/\D+/g, ''), 10);

async function snapshot(page, st, tag) {
  const sig = createHash('sha1').update(JSON.stringify([st.url, st.position, st.actions.map((a) => a.nom), st.objectifs.titre])).digest('hex').slice(0, 10);
  const seen = readJSON(`${D}/signatures.json`, {});
  if (seen[sig]) return;
  const html = await page.content();
  const name = `${now().replace(/[:.]/g, '-')}-${tag}-${sig}.html`;
  writeFileSync(`${D}/pages/${name}`, html);
  seen[sig] = name; writeJSON(`${D}/signatures.json`, seen);
}

async function doStep(page, step) {
  if (step.act) {
    const ok = await page.evaluate((nom) => {
      const n = [...document.querySelectorAll('#j-actions .act')].find((x) => x.title === nom);
      if (n) { n.click(); return true; }
      const a = [...document.querySelectorAll('#actions-disponibles a[id], #actions a[id]')].find((x) => (x.querySelector('img')?.alt || x.title) === nom);
      if (!a) return false; (a.querySelector('img') || a).click(); return true;
    }, step.act);
    if (!ok) return { skipped: `action absente: ${step.act}` };
  } else if (step.move) {
    const ok = await page.evaluate((id) => {
      const nom = { d36: 'Nord-Ouest', d37: 'Nord', d38: 'Nord-Est', d39: 'Est', d40: 'Ouest', d41: 'Sud-Ouest', d42: 'Sud', d43: 'Sud-Est' }[id];
      const n = [...document.querySelectorAll('#j-vois [data-act]')].find((c) => c.title.split(' : ')[0] === nom);
      if (n) { n.click(); return true; }
      const a = document.getElementById(id); if (!a) return false; a.click(); return true; }, step.move);
    if (!ok) return { skipped: `déplacement absent: ${step.move}` };
  } else if (step.eat) {
    const ok = await page.evaluate((eat) => {
      const f = document.querySelector('form#seNourrir') || document.querySelector('form[action*="se_nourrir"]');
      if (!f) return false;
      for (const [k, v] of Object.entries(eat)) { const i = f.elements.namedItem(k); if (i) i.value = String(v); }
      // Submit after evaluate returns: a navigation inside evaluate destroys its context.
      setTimeout(() => f.submit(), 100); return true;
    }, step.eat);
    if (!ok) return { skipped: 'formulaire se nourrir absent' };
    await page.waitForNavigation({ waitUntil: 'domcontentloaded', timeout: 30000 }).catch(() => {});
    if (!/\/jeu\/jouer\.html/.test(page.url())) return load(page);
  } else if (step.craft) {
    // {"craft": {"page": "/jeu/fabrication.html?id=15", "id": 80, "quantite": 1}}: submits the fabricable's form on that page.
    await page.goto(new URL(step.craft.page, BASE).href, { waitUntil: 'domcontentloaded', timeout: 60000 });
    await sleep(2500);
    const ok = await page.evaluate((c) => {
      const neuf = document.getElementById('f-form'); // interface « 2027 »: one form, the recipes are in FAB
      if (neuf) {
        const r = (typeof FAB === 'object' ? FAB.recettes : []).find((x) => (c.id ? String(x.id) === String(c.id) : x.nom === c.name));
        if (!r || (r.ing || []).some((i) => i.stock < i.n * (c.quantite || 1))) return false;
        neuf.fabricable.value = r.id; neuf.quantite.value = c.quantite || 1;
        setTimeout(() => neuf.submit(), 100); return true;
      }
      // c.id: the fabricable id; c.name: the alt of the product image (its form is in the same .fabrication-element-gauche)
      const h = c.id ? document.querySelector(`form[action*="fabriquer_objet"] input[name="fabricable"][value="${c.id}"]`)
        : [...document.querySelectorAll('form[action*="fabriquer_objet"] input[name="fabricable"]')]
          .find((i) => i.form.closest('.fabrication-element-gauche')?.querySelector('img')?.alt === c.name);
      if (!h) return false;
      const f = h.form; const q = f.elements.namedItem('quantite'); if (q) q.value = String(c.quantite || 1);
      setTimeout(() => f.submit(), 100); return true;
    }, step.craft);
    if (!ok) return { skipped: `fabrication absente: ${step.craft.id || step.craft.name}` };
    await page.waitForNavigation({ waitUntil: 'domcontentloaded', timeout: 30000 }).catch(() => {});
    await sleep(2500);
    const name = `${now().replace(/[:.]/g, '-')}-craft-${step.craft.id || String(step.craft.name).replace(/[^\w]+/g, '_')}`;
    writeFileSync(`${D}/pages/${name}`, await page.content());
    if (!/\/jeu\/jouer\.html/.test(page.url())) return load(page);
  } else if (step.goto) {
    // Plain navigation to a game page (e.g. /jeu/niveau_suivant.html); the page is always saved.
    await page.goto(new URL(step.goto, BASE).href, { waitUntil: 'domcontentloaded', timeout: 60000 });
    await sleep(2500);
    let clicked = null;
    if (step.click) {
      // Optional button on that page (e.g. the daily climb '#pr-go' on presence.html): clicked when present.
      clicked = await page.evaluate((sel) => { const b = document.querySelector(sel); if (!b) return false; b.click(); return true; }, step.click);
      await sleep(4000);
    }
    const name = `${now().replace(/[:.]/g, '-')}-goto-${step.goto.replace(/^\//, '').replace(/[^\w.-]+/g, '_')}`;
    writeFileSync(`${D}/pages/${name}`, await page.content());
    if (step.click) log({ goto: step.goto, click: step.click, clicked, texte: await page.evaluate(() => (document.querySelector('#pr-panneau') || document.body).innerText.replace(/\s+/g, ' ').slice(0, 300)) });
    if (!/\/jeu\/jouer\.html/.test(page.url())) return load(page);
  } else return { skipped: 'étape inconnue' };
  await sleep(3500);
  if (/\/jeu\/combat\.html/.test(page.url())) {
    // A hunt lands on combat.html: keep the page, log the end of the fight, then back to jouer.html.
    writeFileSync(`${D}/pages/${now().replace(/[:.]/g, '-')}-combat`, await page.content());
    const fin = await page.evaluate(() => {
      const t = document.body.innerText.replace(/\s+/g, ' ');
      const m = t.match(/Vous combattez un\(e\) (.+?) Caractéristiques de l'animal (.+?) Vos caractéristiques/);
      const end = t.match(/(Vous (?:n'avez pu|avez)[^.]*?(?:Votre santé est de \d+% à l'issue du combat))/);
      return [m && `${m[1]} (${m[2]})`, end && end[1]].filter(Boolean).join(' : ') || t.slice(0, 300);
    });
    const st = await load(page);
    return { ...st, resultat: fin };
  }
  return page.evaluate(READ);
}

// Shaolan on foot, row A to I, column 1 to 9: '#' is water (data/islands/shaolan.yaml).
const LAND = ['#.####..#', '.........', '.........', '#..##....', '###......', '#........', '.........', '.........', '#........'].map((r) => [...r]);
// {"to": "C-5"}: first arrow of the shortest way on foot to that cell, '' when there or when no way exists.
// `blocked` holds the "cell arrow" pairs the game refused.
const blocked = new Set();
function towards(st, to) {
  const cell = (t) => { const m = String(t).match(/([A-Z])-?(\d+)/); return m && [m[1].charCodeAt(0) - 65, +m[2] - 1]; };
  const a = cell((st.position || '').match(/\(([A-Z]-\d+)\)/)?.[1]), b = cell(to);
  if (!a || !b) return '';
  const DIR = { d37: [-1, 0], d39: [0, 1], d40: [0, -1], d42: [1, 0], d36: [-1, -1], d38: [-1, 1], d41: [1, -1], d43: [1, 1] };
  const seen = new Set([a.join()]), queue = [[a, '']];
  while (queue.length) {
    const [c, first] = queue.shift();
    if (c[0] === b[0] && c[1] === b[1]) return first;
    for (const d in DIR) {
      const n = [c[0] + DIR[d][0], c[1] + DIR[d][1]];
      if (LAND[n[0]]?.[n[1]] !== '.' || seen.has(n.join()) || blocked.has(c.join() + d)) continue;
      if (!first && !(st.deplacements || []).includes(d)) continue;
      seen.add(n.join()); queue.push([n, first || d]);
    }
  }
  return '';
}

async function crawl(page) {
  const req = readJSON(`${D}/crawl.json`, null);
  if (!req?.urls?.length) return;
  rmSync(`${D}/crawl.json`, { force: true });
  for (const u of req.urls) {
    const r = await page.evaluate(async (url) => {
      const res = await fetch(url, { credentials: 'include', redirect: 'manual' });
      const b = new Uint8Array(await res.arrayBuffer());
      return { status: res.status, type: res.headers.get('content-type'), b64: btoa(Array.from(b, (c) => String.fromCharCode(c)).join('')) };
    }, new URL(u, BASE).href).catch((e) => ({ status: 0, err: e.message }));
    const safe = new URL(u, BASE).pathname.replace(/^\//, '').replace(/[^\w.-]+/g, '_') + (new URL(u, BASE).search ? '__' + new URL(u, BASE).search.slice(1).replace(/[^\w.=-]+/g, '_') : '');
    if (r.b64 !== undefined) writeFileSync(`${D}/pages/crawl-${safe}`, Buffer.from(r.b64, 'base64'));
    log({ crawl: u, status: r.status, err: r.err });
    await sleep(rnd([2000, 5000]));
  }
}

async function cycle(page) {
  const plan = { ...DEFAULT_PLAN, ...readJSON(`${D}/plan.json`, {}) };
  const prog = readJSON(`${D}/progress.json`, { index: 0, planId: null });
  if (prog.planId !== plan.id) { prog.index = 0; prog.rep = 0; prog.planId = plan.id; }
  let st = await load(page);
  writeJSON(`${D}/status.json`, { t: now(), ...st, plan: { id: plan.id, enabled: plan.enabled, index: prog.index, steps: plan.steps.length } });
  log({ releve: true, energie: st.energie, jauges: st.jauges.map((j) => j.txt + ' ' + j.w), position: st.position });
  await snapshot(page, st, 'cycle');
  await crawl(page);
  if (/coma/.test(st.url)) {
    log({ coma: true, url: st.url });
    if (plan.wakeFromComa) {
      const woke = await page.evaluate(() => { const a = document.querySelector('a[href*="sortir_coma"]'); if (!a) return false; a.click(); return true; });
      if (woke) {
        await sleep(4000); log({ action: 'sortir du coma', after: await page.evaluate(READ) });
        // one wakes at the camp: a plan that starts there (plan.fromCamp) starts over instead of moving from the wrong cell
        if (plan.fromCamp) { prog.index = 0; prog.rep = 0; writeJSON(`${D}/progress.json`, prog); }
      }
    }
    return plan;
  }
  if (!plan.enabled || !plan.steps.length) return plan;
  // plan.tea {id, below}: drinks a free item (sachet de thé, retro id 13, +30 % at <= 50 %) through utiliser.html each
  // time the energy is at or under `below`; stops for this cycle as soon as one gives nothing (none left, refused).
  let tea = plan.tea && plan.tea.id ? plan.tea : null;
  // plan.use [{id, jauge, below}]: uses an owned item (utiliser.html?id) when the gauge (#icone-faim, #icone-soif...,
  // width out of 160 px) is under `below` %; dropped for this cycle once it no longer raises the gauge (none left).
  let uses = Array.isArray(plan.use) ? plan.use.filter((u) => u.id && u.jauge) : [];
  const jauge = (s, id) => { const j = s.jauges?.find((x) => x.id === id); return j ? parseFloat(String(j.w).split('/')[1]) / 1.6 : NaN; };
  for (;;) {
    const u = uses.find((x) => jauge(st, x.jauge) < (x.below ?? 40));
    if (u) {
      const before = jauge(st, u.jauge);
      await doStep(page, { goto: `/jeu/utiliser.html?id=${u.id}` });
      st = await load(page);
      log({ utiliser: u.id, jauge: u.jauge, avant: Math.round(before), apres: Math.round(jauge(st, u.jauge)) });
      if (!(jauge(st, u.jauge) > before)) uses = uses.filter((x) => x !== u);
      await sleep(rnd(plan.actionDelaySec) * 1000);
      continue;
    }
    if (tea && pct(st.energie) <= (tea.below ?? 50)) {
      const before = st.energie;
      const after = await doStep(page, { goto: `/jeu/utiliser.html?id=${tea.id}` });
      const now2 = after.energie !== undefined ? after : await load(page);
      log({ the: tea.id, resultat: now2.resultat, energie: `${before} -> ${now2.energie}` });
      st = await load(page);
      // refused above 50 % (guarana rule, boutique.html): fall back to 50 %, then give up for this cycle
      if (!(pct(st.energie) > pct(before))) tea = pct(before) > 50 ? { ...tea, below: 50 } : null;
      await sleep(rnd(plan.actionDelaySec) * 1000);
      continue;
    }
    if (!(pct(st.energie) > plan.minEnergy)) break;
    if (prog.index >= plan.steps.length) { if (plan.repeat) prog.index = 0; else break; }
    let step = plan.steps[prog.index];
    if (step.to) {
      const d = towards(st, step.to);
      if (!d) { prog.index++; prog.rep = 0; writeJSON(`${D}/progress.json`, prog); continue; }
      step = { move: d, times: 99, optional: true, vers: step.to }; // until towards() says we are there
    }
    const before = st.energie;
    const after = await doStep(page, step);
    // a refused arrow (water, fence) is never tried again from that cell
    if (step.vers && !after.skipped && after.position === st.position) {
      const m = (st.position || '').match(/\(([A-Z])-(\d+)\)/);
      if (m) blocked.add([m[1].charCodeAt(0) - 65, +m[2] - 1].join() + step.move);
    }
    // step.times: repeat this step N times before moving on; step.optional: a skip never stops the cycle.
    prog.rep = (prog.rep || 0) + 1;
    if (after.skipped || prog.rep >= (step.times || 1)) { prog.index++; prog.rep = 0; }
    writeJSON(`${D}/progress.json`, prog);
    if (after.skipped) { log({ step, skipped: after.skipped }); if (plan.stopOnSkip !== false && !step.optional) break; continue; }
    log({ step, resultat: after.resultat, energie: `${before} -> ${after.energie}`, position: after.position, objectifs: after.objectifs });
    st = after;
    await snapshot(page, st, 'apres');
    if (/coma/.test(page.url())) break;
    await sleep(rnd(plan.actionDelaySec) * 1000);
  }
  writeJSON(`${D}/status.json`, { t: now(), ...(await page.evaluate(READ)), plan: { id: plan.id, enabled: plan.enabled, index: prog.index, steps: plan.steps.length } });
  return plan;
}

const browser = await connect();
for (;;) {
  let plan = DEFAULT_PLAN;
  try { plan = await cycle(await gamePage(browser)); }
  catch (e) { log({ erreur: e.message }); }
  if (existsSync(`${D}/now`)) { rmSync(`${D}/now`); continue; }
  const wait = rnd(plan.cycleMinutes) * 60000;
  for (let t = 0; t < wait && !existsSync(`${D}/now`); t += 10000) await sleep(10000);
}
