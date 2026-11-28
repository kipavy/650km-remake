<!--
function getMouseCoord(e,type) {
	var posx = 0;
	var posy = 0;
	if (!e) var e = window.event;
	if (e.pageX || e.pageY){
		posx = e.pageX;
		posy = e.pageY;
	}
	else if (e.clientX || e.clientY){
		posx = e.clientX + document.body.scrollLeft
			+ document.documentElement.scrollLeft;
		posy = e.clientY + document.body.scrollTop
			+ document.documentElement.scrollTop;
	}

	if(type == 'x' ) return posx;
	if( type == 'y' ) return posy;
}


function affiche(action,contenu){
    var voir;

    if (action == "cache"){
        voir = "hidden";
        contenu = "";
    }
    else {
        voir = "visible";
    }
    
    document.getElementById("bulle").innerHTML = contenu;
    
    
    function init() {
        document.onmousemove=mousemove;
    }
    
    function mousemove(e) {
        var DocRef;
        Mouse_X = getMouseCoord(e,'x');
        Mouse_Y = getMouseCoord(e,'y');
 
        var Obj =  document.getElementById("bulle");

        with (Obj){
            if (voir == "visible") {
                style.top  = Mouse_Y +20 +"px";
                style.left = ( Mouse_X  ) +"px";
            } else {
                style.top  = 0 +"px";
                style.left = 0 +"px";
            }
            style.visibility = voir;
        }
    }

    init();
}

function afficheAvecImage(action,contenu){
    var voir;

    if (action == "cache"){
        voir = "hidden";
        contenu = "";
    }
    else {
        voir = "visible";
    }
    
    document.getElementById("bulle-image").innerHTML = contenu;
    
    
    function init() {
        document.onmousemove=mousemove;
    }
    
    function mousemove(e) {
        var DocRef;
        Mouse_X = getMouseCoord(e,'x');
        Mouse_Y = getMouseCoord(e,'y');
 
        var Obj =  document.getElementById("bulle-image");

        with (Obj){
            if (voir == "visible") {
                style.top  = Mouse_Y +20 +"px";
                style.left = ( Mouse_X  ) +"px";
            } else {
                style.top  = 0 +"px";
                style.left = 0 +"px";
            }
            style.visibility = voir;
        }
    }

    init();
}
//-->