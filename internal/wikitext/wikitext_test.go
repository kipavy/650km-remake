package wikitext

import (
	"reflect"
	"testing"
)

const ficheterrain = `{{Ficheterrain
|banniere=[[File:BG_Clairiere.jpg|center]]
|nom=Clairière
|action=[[Fichier:Chasser.gif]] {{action|Poser un piège à loup}}
'''Autre:''' Creuser
|bestiaire= {{animal|Aigle}}  {{animal|Cerf}}
  {{animal|Chèvre}}
|rvégétales={{végétal|Millepertuis}} {{végétal|Euphraise}}
|cMokona=8 cases
|cnMokona=D5, D6, D7, E4, E5, E6, E7, F6
}}`

const ramassage = `{| class="wikitable" align="center"
|-
| rowspan="3"  style="background:#ffffff"| [[Image:Feuille.gif|link=Ressources de base#Feuille]]
|'''Action'''
|align="center" valign="top" style="width:100px; font-size:smaller;"|[[Fichier:Ramasser des feuilles.gif]]<br/>Ramasser des feuilles
|align="center" valign="top" style="width:100px; font-size:smaller;"|[[Fichier:Couper des feuilles.gif]]<br/>Couper des feuilles
|-
|'''Quantité'''
|Normale
|Haute
|-
|'''Nécessite'''
|
|[[Image:Hache_de_bûcheron.gif|30px|link=Bidouilles_d'outillage#Hache_de_bûcheron]]
|-
|}`

func TestTemplatesFicheterrain(t *testing.T) {
	ts := Templates(ficheterrain, "ficheterrain")
	if len(ts) != 1 {
		t.Fatalf("got %d templates", len(ts))
	}
	p := ts[0].Params
	if p["nom"] != "Clairière" {
		t.Errorf("nom = %q", p["nom"])
	}
	if p["cnMokona"] != "D5, D6, D7, E4, E5, E6, E7, F6" {
		t.Errorf("cnMokona = %q", p["cnMokona"])
	}
	if got := Inner(p["bestiaire"], "animal"); !reflect.DeepEqual(got, []string{"Aigle", "Cerf", "Chèvre"}) {
		t.Errorf("bestiaire = %v", got)
	}
	if got := Inner(p["rvégétales"], "végétal"); len(got) != 2 {
		t.Errorf("rvégétales = %v", got)
	}
	if got := Inner(ficheterrain, "action"); !reflect.DeepEqual(got, []string{"Poser un piège à loup"}) {
		t.Errorf("nested action = %v", got)
	}
}

func TestTemplatesNestedAndPositional(t *testing.T) {
	ts := Templates("{{Outer|a|k = {{inner|x|y}} |[[L|l]]}} {{inner|z}}", "inner")
	if len(ts) != 2 || ts[0].Params["2"] != "y" || ts[1].Params["1"] != "z" {
		t.Fatalf("got %+v", ts)
	}
	o := Templates("{{Outer|a|k = {{inner|x|y}} |[[L|l]]}}", "outer")
	if len(o) != 1 || o[0].Params["1"] != "a" || o[0].Params["k"] != "{{inner|x|y}}" || o[0].Params["2"] != "[[L|l]]" {
		t.Fatalf("got %+v", o)
	}
}

func TestTableColspanRowspan(t *testing.T) {
	rows := Table(ramassage)
	if len(rows) != 3 {
		t.Fatalf("rows = %v", rows)
	}
	want := []string{"[[Image:Feuille.gif|link=Ressources de base#Feuille]]", "'''Quantité'''", "Normale", "Haute"}
	if !reflect.DeepEqual(rows[1], want) {
		t.Errorf("row1 = %q", rows[1])
	}
	if rows[2][0] != want[0] || rows[2][2] != "" {
		t.Errorf("row2 = %q", rows[2])
	}
	if got := FileLinks(rows[0][2]); !reflect.DeepEqual(got, []string{"Ramasser des feuilles.gif"}) {
		t.Errorf("filelinks = %v", got)
	}
}

func TestTablesMultipleAndInline(t *testing.T) {
	src := "{|\n! A !! B\n|-\n| 1 || style=\"x\"|2\n| colspan=\"2\"|3\n|}\ntext\n{|\n|x\n|}"
	ts := Tables(src)
	if len(ts) != 2 {
		t.Fatalf("tables = %v", ts)
	}
	want := [][]string{{"A", "B"}, {"1", "2", "3", "3"}}
	if !reflect.DeepEqual(ts[0], want) {
		t.Errorf("t0 = %q", ts[0])
	}
}

func TestFileLinks(t *testing.T) {
	got := FileLinks("[[Fichier:Chasser.gif]] [[Image:Bois.gif|30px|link=X]]")
	if !reflect.DeepEqual(got, []string{"Chasser.gif", "Bois.gif"}) {
		t.Errorf("got %v", got)
	}
	if got := FileLinks("[[File:A b.png|x]] [[Autre]]"); !reflect.DeepEqual(got, []string{"A b.png"}) {
		t.Errorf("got %v", got)
	}
}

func TestInner(t *testing.T) {
	got := Inner("{{animal|Aigle}} {{animal|Cerf}}", "animal")
	if !reflect.DeepEqual(got, []string{"Aigle", "Cerf"}) {
		t.Errorf("got %v", got)
	}
	if got := Inner("{{ Animal |Lynx}}", "animal"); !reflect.DeepEqual(got, []string{"Lynx"}) {
		t.Errorf("case/space: %v", got)
	}
}

func TestPlainText(t *testing.T) {
	got := PlainText("[[Fichier:X.gif]]'''Gras''' [[#Clairière|la clairière]] et [[Bois]]<br/>fin <small>ok</small>")
	if got != "Gras la clairière et Bois fin ok" {
		t.Errorf("got %q", got)
	}
}
