function ajax_action(div) {
    $$(div).each(function(element) {
        element.addEvent('click', function(e){
            e = new Event(e).stop();
            
            $('bloc-resultat-message').empty();
            $('loading').addClass('ajax-loading');
            
            var id;
            if (element.id.substring(0, 1) == 'd') {
                id = element.id.substring(1, 3);
            } else {
                id = element.id;
            }
            
            var url = "/jeu/action.html?id=" + id + "&amp;t=" + new Date().getTime();

            var xhr = new XHR({method:'get', onSuccess:showSuccessAction, onFailure:showFailureAction}).send(url);
        });
    });
};

function ajax_objectif(div) {
    $$(div).each(function(element) {
        element.addEvent('click', function(e){
            e = new Event(e).stop();
            
            $('bloc-resultat-message').empty();
            $('loading').addClass('ajax-loading');
            
            var url = "/jeu/refresh_objectif.html?t=" + new Date().getTime();

            var xhr = new XHR({method:'get', onSuccess:showSuccessObjectif, onFailure:showFailureObjectif}).send(url);
        });
    });
};

function showSuccessAction(req, xml) {
    var myStringArray = req.split("###RAWR###");

    if (myStringArray[0] != 11) {
        if (myStringArray[1].indexOf("true") != -1) {
            window.location.replace('/jeu/jouer.html');
        } else {
            $('resultat').innerHTML = myStringArray[2]; 
            $('stats-energie').innerHTML = myStringArray[3];
            $('survivant-sante').innerHTML = myStringArray[4]; 
            $('survivant-faim').innerHTML = myStringArray[5];
            $('survivant-hygiene').innerHTML = myStringArray[6]; 
            $('survivant-soif').innerHTML = myStringArray[7];
            $('maladie').innerHTML = myStringArray[8];
            $('deplacement-case').innerHTML = myStringArray[9];
            $('deplacement-texte').innerHTML = myStringArray[10];
            $('environnement').innerHTML = myStringArray[11];
            $('actions-environnement').innerHTML = myStringArray[12];
            ajax_action('#actions-environnement a');
            $('actions-objet').innerHTML = myStringArray[13];
            $('manger').innerHTML = myStringArray[14];
            $('inventaire-joueur').innerHTML = myStringArray[15];
            $('bloc-carte').innerHTML = myStringArray[16];
            $('info-joueur-nom-ile').innerHTML = myStringArray[17]; rafraichirObjectifs();
        }                    
    } else {
        window.location.replace('/jeu/combat.html');
    }
}

// Dekronia 8 nov. 2026 : objectifs mis a jour apres chaque action, sans clic sur Actualiser
function rafraichirObjectifs() {
    if (!$('objectifs')) return;
    new XHR({method:'get', onSuccess:function(req) {
        $('objectifs').innerHTML = req;
        ajax_objectif('#refreshObjectif');
    }}).send("/jeu/refresh_objectif.html?t=" + new Date().getTime());
}

function showFailureAction() {
}

function showSuccessObjectif(req, xml) {
    $('objectifs').innerHTML = req;
    ajax_objectif('#refreshObjectif');
    $('loading').removeClass('ajax-loading');
}

function showFailureObjectif(req, xml) {
}

window.addEvent('domready', function(){
    ajax_action('#deplacement-fleche a');    
    ajax_action('#actions-environnement a');
    ajax_objectif('#refreshObjectif');
});