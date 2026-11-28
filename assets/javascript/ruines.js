// Remake, guess: not an asset of the original game (plan 4b). ajax.js (kept byte for byte) binds only the arrows of
// #deplacement-fleche; in the ruins, the arrows are in #deplacement-fleche-ruine (deplacement.css of the retro), so
// this script binds them the same way. Loaded after ajax.js, on jouer.html in the ruins only.
window.addEvent('domready', function(){
    ajax_action('#deplacement-fleche-ruine a');
});
