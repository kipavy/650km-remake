// Le tir aux lapins : script du remake. Le serveur tire les cibles et rejoue les tirs envoyés : les calculs ci-dessous
// doivent rester ceux de internal/game/rabbit.go (RabbitScore), le score affiché n'est qu'une estimation.
(function () {
  function el(id) { return document.getElementById(id); }
  var champ = el('lapins'), ecran = el('lapins-ecran');
  if (!champ) { return; }
  var LARGEUR = champ.clientWidth, RECHARGE = 150, FIN_MAX = 120000;
  var jeu = null;
  var images = { lapin: 'Lapin.gif', joueur: 'Lapin.gif', bleu: 'Lapin.gif', rose: 'Lapin_Rose.gif', pigeon: 'Pigeon.gif', messager: 'Pigeon.gif' };

  function envoyer(url, corps, suite) {
    fetch(url, { method: 'POST', credentials: 'same-origin', headers: { 'Content-Type': 'application/json' }, body: corps })
      .then(function (r) { return r.json(); })
      .then(suite)
      .catch(function () { message('La connexion au serveur a échoué.'); });
  }
  function message(texte) {
    ecran.textContent = '';
    var p = document.createElement('p');
    p.textContent = texte;
    p.style.cssText = 'font-size:18px;text-align:center;margin-top:120px;white-space:pre-line';
    ecran.appendChild(p);
    ecran.style.display = 'block';
  }
  function centre(c, t) {
    var taille = jeu.rangs[c.l].s, course = c.v * (t - c.t) / 1000;
    return c.d > 0 ? -taille + course : LARGEUR + taille - course;
  }
  function poser(c) {
    var r = jeu.rangs[c.l], d = document.createElement('div'), i = document.createElement('img');
    d.className = 'cible ' + c.k;
    d.style.width = d.style.height = r.s + 'px';
    i.src = '/wiki-img/' + images[c.k];
    i.alt = '';
    if (c.d > 0) { i.style.transform = 'scaleX(-1)'; }
    d.appendChild(i);
    if (c.k === 'joueur') {
      var n = document.createElement('span');
      n.textContent = jeu.nom;
      d.appendChild(n);
    }
    champ.appendChild(d);
    c.div = d;
  }
  function retirer(c) {
    c.fini = true;
    if (c.div) { champ.removeChild(c.div); c.div = null; }
  }
  function afficher(t) {
    el('lapins-temps').textContent = Math.max(0, Math.ceil((jeu.fin - t) / 1000));
    el('lapins-silex').textContent = jeu.silex;
    el('lapins-points').textContent = jeu.score;
    el('lapins-serie').textContent = jeu.serie;
  }
  function flotter(texte, x, y) {
    var d = document.createElement('div');
    d.className = 'points';
    d.textContent = texte;
    d.style.left = (x - 15) + 'px';
    d.style.top = (y - 25) + 'px';
    champ.appendChild(d);
    setTimeout(function () { champ.removeChild(d); }, 700);
  }
  function maintenant() { return Math.floor(performance.now() - jeu.debut); }

  function tirer(e) {
    if (!jeu || jeu.termine) { return; }
    e.preventDefault();
    var t = maintenant();
    if (t < jeu.dernier + RECHARGE || t >= jeu.fin || jeu.silex <= 0) { return; }
    var cadre = champ.getBoundingClientRect();
    var x = e.clientX - cadre.left - champ.clientLeft, y = e.clientY - cadre.top - champ.clientTop;
    jeu.dernier = t;
    jeu.silex--;
    jeu.tirs.push({ t: t, x: x, y: y });
    var touche = null;
    jeu.cibles.forEach(function (c) {
      if (c.touche || c.t > t) { return; }
      var r = jeu.rangs[c.l];
      if (Math.abs(x - centre(c, t)) <= r.s / 2 && Math.abs(y - r.y) <= r.s / 2 && (!touche || r.s > jeu.rangs[touche.l].s)) { touche = c; }
    });
    if (!touche) {
      jeu.serie = 0;
      flotter('raté', x, y);
      return;
    }
    touche.touche = true;
    retirer(touche);
    if (touche.k === 'bleu') {
      jeu.score -= Math.floor(jeu.score / 5);
      jeu.serie = 0;
      flotter('-20%', x, y);
      return;
    }
    if (touche.k === 'rose') {
      jeu.fin = Math.min(jeu.fin + 10000, FIN_MAX);
      flotter('+10 s', x, y);
    } else if (touche.k === 'messager') {
      jeu.silex += 10;
      flotter('+10 silex', x, y);
    } else {
      var gain = touche.k === 'joueur' ? 1000 : Math.floor(touche.v * jeu.rangs[touche.l].f * (10 + jeu.serie) / 100);
      jeu.score += gain;
      flotter('+' + gain, x, y);
    }
    jeu.serie = Math.min(jeu.serie + 1, 10);
  }

  function dessiner() {
    if (jeu.termine) { return; }
    var t = maintenant();
    jeu.cibles.forEach(function (c) {
      if (c.fini || c.t > t) { return; }
      var r = jeu.rangs[c.l], x = centre(c, t);
      if (x < -r.s - 1 || x > LARGEUR + r.s + 1) { retirer(c); return; }
      if (!c.div) { poser(c); }
      c.div.style.transform = 'translate(' + (x - r.s / 2) + 'px,' + (r.y - r.s / 2) + 'px)';
    });
    afficher(t);
    if (t >= jeu.fin || (jeu.silex <= 0)) { finir(); return; }
    requestAnimationFrame(dessiner);
  }
  function finir() {
    jeu.termine = true;
    jeu.cibles.forEach(retirer);
    message('Partie terminée, le palmarès se met à jour...');
    envoyer('/jeu/tir_lapin_fin.html', JSON.stringify(jeu.tirs), function (r) {
      message(r.erreur || ('Votre score : ' + r.score + ' points.\nMeilleur score de la semaine : ' + r.meilleur + (r.place ? ', place ' + r.place + '.' : '.')));
    });
  }

  el('lapins-jouer').onclick = function () {
    this.disabled = true;
    envoyer('/jeu/tir_lapin_debut.html', '', function (r) {
      if (r.erreur) { message(r.erreur); return; }
      jeu = { cibles: r.cibles, rangs: r.rangs, nom: r.nom, silex: r.silex, fin: r.temps, score: 0, serie: 0, tirs: [], dernier: -RECHARGE, debut: performance.now(), termine: false };
      ecran.style.display = 'none';
      requestAnimationFrame(dessiner);
    });
  };
  champ.addEventListener('pointerdown', tirer);
})();
