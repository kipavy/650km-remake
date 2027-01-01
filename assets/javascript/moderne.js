/* Page de jeu de l'interface moderne (remake) : les actions passent par /jeu/action.html, comme ajax.js, puis la page est relue. */
(function () {
    'use strict';
    var occupe = false, journal = [], R = document.getElementById('m-resultat');
    function texte(u) { return fetch(u, { credentials: 'same-origin', cache: 'no-store' }).then(function (r) { if (!r.ok) throw new Error(r.status); return r.text(); }); }
    function erreur() { R.innerHTML = '<p class="m-erreur">Le jeu ne répond pas. Vérifiez votre connexion, puis réessayez.</p>'; }
    function actualiser() {
        return texte('/jeu/jouer.html').then(function (t) {
            var d = new DOMParser().parseFromString(t, 'text/html');
            if (!d.getElementById('m-etat')) { location.href = '/jeu/jouer.html'; return; } // coma, ruines, session finie
            ['m-etat', 'm-faire', 'm-plan', 'm-suite', 'm-jauges', 'm-banniere'].forEach(function (i) { var a = document.getElementById(i), n = d.getElementById(i); if (a && n) a.innerHTML = n.innerHTML; });
            d.querySelectorAll('#m-resultat .m-ligne').forEach(function (l) { ajouter(l.textContent); }); // le journal n'est donné qu'une fois
        });
    }
    function noter(dedans) {
        var ligne = R.textContent.replace(/\s+/g, ' ').trim();
        if (ligne && dedans) { journal.unshift(ligne.length > 90 ? ligne.slice(0, 88) + '…' : ligne); journal = journal.slice(0, 5); }
        document.getElementById('m-journal').innerHTML = '';
        journal.forEach(function (l) { var li = document.createElement('li'); li.textContent = l; document.getElementById('m-journal').appendChild(li); });
    }
    var premiere = true;
    function agir(id) {
        if (occupe) return; occupe = true; document.body.classList.add('m-attend');
        texte('/jeu/action.html?id=' + id + '&t=' + Date.now()).then(function (t) {
            var b = t.split('###RAWR###');
            if (b[0].trim() === '11') { location.href = '/jeu/combat.html'; return; }
            if (b.length < 3 || /true/.test(b[1])) { location.href = '/jeu/jouer.html'; return; }
            noter(!premiere); premiere = false;
            var d = new DOMParser().parseFromString(b[2], 'text/html'), m = d.getElementById('bloc-resultat-message'), im = d.querySelector('#resultat-image img'), q = d.getElementById('resultat-quantite');
            R.innerHTML = '';
            if (q) {
                var g = document.createElement('div'), n = document.createElement('b'), lignes = m.querySelectorAll('#resultat-texte');
                g.className = 'm-gain'; if (im) { im.removeAttribute('width'); im.removeAttribute('height'); g.appendChild(im); }
                n.textContent = '+' + q.textContent.trim(); g.appendChild(n);
                g.appendChild(document.createTextNode(' ' + (lignes[1] ? lignes[1].textContent.replace(/\s+/g, ' ').replace('unités de ', '').trim() : ''))); R.appendChild(g);
                for (var i = 2; i < lignes.length; i++) ajouter(lignes[i].textContent);
            } else if (d.getElementById('message-erreur')) ajouter(d.getElementById('message-erreur').textContent, 'm-erreur');
            else while (m && m.firstChild) R.appendChild(m.firstChild);
            return actualiser();
        }).catch(erreur).then(function () { occupe = false; document.body.classList.remove('m-attend'); });
    }
    function ajouter(t, c) { var p = document.createElement('p'); p.textContent = t.trim(); if (c) p.className = c; R.appendChild(p); }
    document.addEventListener('click', function (e) {
        var b = e.target.closest('[data-act]'); if (b) { agir(b.getAttribute('data-act')); return; }
        var s = e.target.closest('[data-pas]');
        if (s) { var i = s.parentNode.querySelector('input'); i.value = Math.max(0, Math.min(+i.getAttribute('data-stock'), +i.value + +s.getAttribute('data-pas'))) || ''; e.preventDefault(); return; }
        if (e.target.id === 'm-conseil') conseiller();
    });
    /* repas conseillé : les fruits pour la soif, puis le poisson pour la santé et le reste de la faim */
    function conseiller() {
        var f = document.getElementById('m-manger'), v = {};
        document.querySelectorAll('[data-v]').forEach(function (j) { v[j.getAttribute('data-v')] = 100 - j.getAttribute('data-n'); });
        function mettre(n, q) { var i = f.elements[n]; q = Math.max(0, Math.min(+i.getAttribute('data-stock'), Math.ceil(q))); i.value = q || ''; return q; }
        var fruits = mettre('fruits', v.soif), faim = v.faim - fruits, poissons = mettre('poissons', Math.max(v.sante, faim / 2));
        faim -= 2 * poissons; faim -= 5 * mettre('viandes', faim / 5); mettre('coquillages', faim);
    }
    /* clavier : 1 à 9 pour les actions, flèches pour bouger */
    document.addEventListener('keydown', function (e) {
        if (e.ctrlKey || e.altKey || e.metaKey || e.repeat || /INPUT|TEXTAREA|SELECT/.test(e.target.tagName)) return;
        var b = null, fl = { ArrowUp: 'N', ArrowDown: 'S', ArrowLeft: 'O', ArrowRight: 'E' }[e.key];
        if (fl) b = document.querySelector('[data-dir="' + fl + '"]');
        else if (/^[1-9]$/.test(e.key)) b = document.querySelectorAll('.m-actions [data-act]')[e.key - 1];
        if (b) { e.preventDefault(); agir(b.getAttribute('data-act')); }
    });
})();
