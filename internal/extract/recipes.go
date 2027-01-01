package extract

import (
	"fmt"
	"maps"
	"regexp"
	"sort"
	"strings"

	"km650/internal/content"
	"km650/internal/wikitext"
)

const topicItems = "Objets et recettes"

type itemPage struct {
	Title, Category string
}

// itemPages are read in order; the first page defining an item id wins.
var itemPages = []itemPage{
	{"Équipement du campement", "camp"},
	{"Armes", "weapon"},
	{"Boucliers", "shield"},
	{"Bidouilles de fixation", "bidouille"},
	{"Bidouilles d'outillage", "bidouille"},
	{"Bidouilles de cuisine", "bidouille"},
	{"Bidouilles de fonderie", "bidouille"},
	{"Bidouilles de pêche", "bidouille"},
	{"Bidouilles de poterie", "bidouille"},
	{"Bidouilles de santé", "bidouille"},
	{"Bidouilles mécaniques", "bidouille"},
	{"Matières premières", "bidouille"},
	{"Appâts", "bidouille"},
	{"Pièges", "tool"},
	{"Artefacts de caractéristiques", artefact},
	{"Artefacts de santé", artefact},
	{"Artefacts de ressource", artefact},
}

// pageSubcategories gives the retro sub-menu (artefacts.html, bidouilles.html) of the items of a wiki page. The equipment
// sub-menus are set from the category (subcategoryOf).
var pageSubcategories = map[string]string{
	"Bidouilles de fixation": "fixation", "Bidouilles d'outillage": "outillage", "Bidouilles de cuisine": "cuisine",
	"Bidouilles de fonderie": "fonderie", "Bidouilles de pêche": "peche", "Bidouilles de poterie": "poterie",
	"Bidouilles de santé": "sante", "Bidouilles mécaniques": "mecanique", "Matières premières": "matiere_premiere", "Appâts": "chasse",
	"Artefacts de caractéristiques": "caracteristique", "Artefacts de santé": "sante", "Artefacts de ressource": "ressource",
}

// subcategoryOf is the sub-menu of an item: the one of its wiki page for artefacts and bidouilles; weapons and shields are
// under « Armes » (the retro has only Armes and Vêtements; shields are a guess) and clothes under « Vêtements ».
func subcategoryOf(it content.Item, page string) string {
	switch it.Category {
	case "artefact", "bidouille":
		return pageSubcategories[page]
	case "weapon", "shield":
		return "armes"
	case "clothing":
		return "vetements"
	}
	return ""
}

// itemRetroIDs gives each usable item its object id (utiliser.html?id=). As for the actions there is no automatic
// numbering: a usable item missing from the table fails the extraction, so that its id is chosen (and written here) on
// purpose. 13 and 18 are read in the captures (artefacts.html); the others are guesses >= 3000, frozen.
var itemRetroIDs = map[string]struct {
	ID     int
	Source string
}{
	"anti_abces_leger":                      {3000, "guess"},
	"anti_angine_leger":                     {3001, "guess"},
	"anti_asthme_leger":                     {3002, "guess"},
	"anti_bronchite_leger":                  {3003, "guess"},
	"anti_diarrhee_fort":                    {3004, "guess"},
	"anti_diarrhee_leger":                   {3005, "guess"},
	"anti_diarrhee_moyen":                   {3006, "guess"},
	"anti_fievre_fort":                      {3007, "guess"},
	"anti_fievre_leger":                     {3008, "guess"},
	"anti_fievre_moyen":                     {3009, "guess"},
	"anti_rhume_fort":                       {3010, "guess"},
	"anti_rhume_leger":                      {3011, "guess"},
	"anti_rhume_moyen":                      {3012, "guess"},
	"balai_a_pelouse":                       {3013, "guess"},
	"balai_brosse":                          {3014, "guess"},
	"baril_de_vin":                          {3015, "guess"},
	"barre_de_cereales":                     {20, "retro"},
	"baton_d_explosif_leger":                {3017, "guess"},
	"baume_de_soins_leger":                  {3018, "guess"},
	"baume_de_soins_moyen":                  {3019, "guess"},
	"bouteille_de_the_glace":                {39, "retro"},
	"cafe_chaud":                            {3021, "guess"},
	"casse_noisette":                        {3022, "guess"},
	"ciseaux_a_tole":                        {51, "retro"},
	"ciseaux_de_couturier_plaques_or":       {3024, "guess"},
	"couteau_belge":                         {3025, "guess"},
	"detecteur_de_minerai_a_spectre_faible": {3026, "guess"},
	"escabeau":                              {3027, "guess"},
	"fiole_d_anti_poison_leger":             {3028, "guess"},
	"godet_de_fortune":                      {3029, "guess"},
	"graines_de_guarana":                    {3030, "guess"},
	"gros_aimant_rudimentaire":              {3031, "guess"},
	"haka_burger":                           {3032, "guess"},
	"haka_frites":                           {3033, "guess"},
	"haka_soda":                             {3034, "guess"},
	"huile_de_soins_forte":                  {3035, "guess"},
	"lapin_de_paques":                       {3036, "guess"},
	"lingette_parfumee":                     {40, "retro"},
	"lunettes_de_vision_prismatique":        {3038, "guess"},
	"machette_a_bois":                       {3039, "guess"},
	"machette_epaisse":                      {244, "retro"},
	"maillet_en_fonte":                      {3041, "guess"},
	"marteau":                               {47, "retro"},
	"marteau_pointe":                        {3043, "guess"},
	"masse":                                 {3044, "guess"},
	"monocle_de_bijoutier":                  {3045, "guess"},
	"oeuf_de_paques":                        {3046, "guess"},
	"panier_en_osier":                       {3047, "guess"},
	"pansement":                             {17, "retro"},
	"pet_de_lapin":                          {3049, "guess"},
	"petit_moulin_a_eau_rudimentaire":       {3050, "guess"},
	"petite_scie_a_bois":                    {3051, "guess"},
	"pomme_bleue":                           {3052, "guess"},
	"poste_a_soudure":                       {3053, "guess"},
	"rasoir_jetable":                        {3054, "guess"},
	"rateau_de_plage":                       {249, "retro"},
	"sachet_de_riz":                         {43, "retro"},
	"sachet_de_the":                         {13, "retro"},
	"scalpel":                               {64, "retro"},
	"scie_a_metaux":                         {3058, "guess"},
	"sirop":                                 {3059, "guess"},
	"tube_d_aspirine":                       {18, "retro"},
	"vaccin":                                {3060, "guess"},
	// idols of the Ancients (plan 4)
	"idole_d_inaho":    {3061, "guess"},
	"idole_de_karaho":  {3062, "guess"},
	"idole_de_melanah": {3063, "guess"},
	"idole_de_mokona":  {3064, "guess"},
	"idole_de_shaolan": {3065, "guess"},
	// artefacts of the official help (artefacts.go); « retro »: read on artefacts.html, 2026-12-30
	"boite_d_asticots":               {41, "retro"},
	"boite_d_allumettes":             {54, "retro"},
	"fusee_de_detresse":              {55, "retro"},
	"boussole_electronique":          {67, "retro"},
	"boite_de_pansements":            {68, "retro"},
	"kit_de_couture":                 {3066, "guess"},
	"fil_et_aiguille":                {3067, "guess"},
	"pierre_d_affutage":              {3068, "guess"},
	"boite_de_the":                   {3069, "guess"},
	"boite_a_pharmacie":              {3070, "guess"},
	"savon_de_marseille":             {3071, "guess"},
	"baton_de_sourcier":              {3072, "guess"},
	"longue_vue":                     {3073, "guess"},
	"bidon_d_essence":                {3074, "guess"},
	"crecelle_en_bois":               {3075, "guess"},
	"croquettes_pour_chien":          {3076, "guess"},
	"petit_appeau":                   {3077, "guess"},
	"loupe":                          {3078, "guess"},
	"grosse_branche":                 {3079, "guess"},
	"armoire_normande":               {3080, "guess"},
	"feuille_de_bananier":            {3081, "guess"},
	"ramette_de_papier":              {3082, "guess"},
	"fruits_exotiques":               {3083, "guess"},
	"squelette_d_animal":             {3084, "guess"},
	"statue_grecque":                 {3085, "guess"},
	"vieille_couverture":             {3086, "guess"},
	"sac_de_plantes":                 {3087, "guess"},
	"secateur":                       {3088, "guess"},
	"trefle_a_quatre_feuilles":       {3090, "guess"},
	"compteur_kilometrique_portatif": {3091, "guess"},
	"cadeau_de_la_saint_valentin":    {3092, "guess"},
	"castor_aux_longues_dents":       {3093, "guess"},
	"souvenir_du_printemps":          {3094, "guess"},
	"poisson_d_avril":                {3095, "guess"},
	"gratte_algues":                  {3096, "guess"},
	"gratte_algues_parfait":          {3097, "guess"},
	"filet_a_papillons":              {3098, "guess"},
	"haka_menu_1":                    {3099, "guess"},
	"torche":                         {3089, "guess"},
}

// artefact pages only contribute items that have a modelled use.
const artefact = "artefact"

var (
	levelRe    = regexp.MustCompile(`(?i)niveau\s*(\d+)`)
	bookNumRe  = regexp.MustCompile(`Livre\s+(\d+)`)
	slots      = map[string]string{"weapon": "arme", "shield": "bouclier"}
	boatItemID = "barque"
	hammockID  = "hamac"
)

// costRowsIgnored lists Coût de fabrication rows contradicted by the rest of the wiki.
var costRowsIgnored = map[string]string{
	"moule_en_sable_a_vert_pour_gros_fer_de_masse": "lignes petit/gros fer de masse inversées (liens croisés ; les totaux de la même page, " +
		"Bidouilles de fonderie et Livres.wiki donnent 100 argile + 100 sable à vert, Livre du forgeron 3)",
	"moule_en_sable_a_vert_pour_petit_fer_de_masse": "lignes petit/gros fer de masse inversées (liens croisés ; les totaux de la même page, " +
		"Bidouilles de fonderie et Livres.wiki donnent 50 argile + 50 sable à vert, Livre du forgeron 2)",
}

type rawItem struct {
	content.Item
	Page     string
	Needs    []ingredient
	BookRef  string // book name as written on the wiki
	BookCell string // full unlock cell, for logging conditions we cannot model
	Count    int
	AmmoRefs [][]string // candidate names of each ammunition, in wiki order
	RawUse   *rawUse
}

// ItemsAndRecipes extracts books, camp equipment, clothes, weapons, shields,
// bidouilles, raw materials and traps, with their recipes.
func ItemsAndRecipes(dir string) ([]content.Item, []content.Recipe, error) {
	return itemsAndRecipes(dir, nil)
}

func itemsAndRecipes(dir string, log *Log) ([]content.Item, []content.Recipe, error) {
	books, bookIDs, unlocks, err := bookItems(dir, log)
	if err != nil {
		return nil, nil, err
	}
	res, err := resources(dir, nil)
	if err != nil {
		return nil, nil, err
	}
	isResource := map[string]bool{}
	byImage := map[string]string{}
	for _, r := range res {
		isResource[r.ID] = true
		byImage[r.Image] = r.ID
	}

	items := map[string]content.Item{}
	for _, b := range books {
		items[b.ID] = b
		byImage[b.Image] = b.ID
	}
	var raws []rawItem
	for _, p := range itemPages {
		src, err := readPage(dir, p.Title)
		if err != nil {
			return nil, nil, err
		}
		raws = append(raws, rowItems(p, src)...)
	}
	src, err := readPage(dir, "Vêtements")
	if err != nil {
		return nil, nil, err
	}
	raws = append(raws, clothes(src, log)...)

	helped := helpArtefacts()
	recipeFrom := map[string]rawItem{}
	kept := map[string]rawItem{}
	for _, r := range raws {
		if r.Category == artefact && r.RawUse == nil {
			if _, dup := items[r.ID]; !dup && helped[r.ID].name == "" {
				log.Add("Non modélisé", "artefact %s (%s) ignoré : effet non modélisé", r.ID, r.Page)
			}
			continue
		}
		if isResource[r.ID] {
			log.Add(topicItems, "%s (%s) est déjà une ressource ; pas d'objet créé", r.ID, r.Page)
			continue
		}
		if prev, dup := items[r.ID]; dup {
			if prev.Category != r.Category || recipeFrom[r.ID].Page != r.Page {
				log.Add(topicItems, "%s décrit aussi dans %s ; fiche de %s gardée", r.ID, r.Page, recipeFrom[r.ID].Page)
			}
		} else {
			r.Item.Subcategory = subcategoryOf(r.Item, r.Page)
			items[r.ID] = r.Item
			byImage[r.Image] = r.ID
			kept[r.ID] = r
		}
		if _, has := recipeFrom[r.ID]; !has || len(recipeFrom[r.ID].Needs) == 0 {
			recipeFrom[r.ID] = r
		}
	}

	addHelpArtefacts(items, res)

	resolve := func(in ingredient) string {
		for _, n := range in.Names {
			id := ID(n)
			if isResource[id] {
				return id
			}
			if _, ok := items[id]; ok {
				return id
			}
		}
		for _, n := range in.Names {
			if id, ok := byImage[fileName(n)+".gif"]; ok {
				return id
			}
		}
		return ""
	}
	for _, id := range sortedKeys(kept) {
		items[id] = resolveItemRefs(kept[id], items[id], resolve, isResource, log)
	}
	pageRecipes := map[string]content.Recipe{}
	for _, id := range sortedKeys(recipeFrom) {
		if r := recipeFrom[id]; len(r.Needs) > 0 {
			if rec, ok := buildRecipe(r, resolve, bookIDs, log); ok {
				pageRecipes[id] = rec
			}
		}
	}
	cost, err := costRecipes(dir)
	if err != nil {
		return nil, nil, err
	}
	costRecipes := map[string]content.Recipe{}
	for _, c := range cost {
		if why, ok := costRowsIgnored[c.ID]; ok {
			log.Add("Corrections", "Coût de fabrication, ligne %s ignorée : %s", c.ID, why)
			continue
		}
		if _, ok := items[c.ID]; !ok {
			log.Add(topicItems, "Coût de fabrication : %s n'a pas de fiche objet ; recette ignorée", c.ID)
			continue
		}
		if rec, ok := buildRecipe(c, resolve, bookIDs, log); ok {
			costRecipes[c.ID] = rec
		}
	}
	// Coût de fabrication wins for ingredients and batch size; the book is
	// voted between Coût de fabrication, the item page and Livres.wiki.
	recipes := map[string]content.Recipe{}
	for id, page := range pageRecipes {
		recipes[id] = page
	}
	for id, c := range costRecipes {
		if page, ok := pageRecipes[id]; ok && (fmt.Sprint(page.Needs) != fmt.Sprint(c.Needs) || page.Count != c.Count) {
			log.Add(topicItems, "%s : Coût de fabrication (%v, lot %d) l'emporte sur la fiche objet (%v, lot %d)",
				id, c.Needs, c.Count, page.Needs, page.Count)
		}
		recipes[id] = c
	}
	for id, rec := range recipes {
		rec.Book = voteBook(id,
			[]string{"Coût de fabrication", "fiche objet", "Livres.wiki"},
			[]string{costRecipes[id].Book, pageRecipes[id].Book, unlocks[id]}, log)
		recipes[id] = rec
	}

	qItems, qRecipes, err := questItems(dir, log)
	if err != nil {
		return nil, nil, err
	}
	idols, err := idolItems(dir, log)
	if err != nil {
		return nil, nil, err
	}
	torch, err := torchItems(dir, log)
	if err != nil {
		return nil, nil, err
	}
	idols = append(idols, torch...)
	for _, it := range append(qItems, idols...) {
		if isResource[it.ID] {
			log.Add(topicItems, "%s (%s) est déjà une ressource ; pas d'objet créé", it.ID, it.Category)
			continue
		}
		if prev, dup := items[it.ID]; dup {
			log.Add(topicItems, "%s (objet de quête ou idole) existe déjà ; fiche %s (%s) gardée", it.ID, prev.Category, prev.Source)
			continue
		}
		items[it.ID] = it
	}
	for _, rec := range qRecipes {
		recipes[rec.Item] = rec // no book: the quest recipes are free (fabrication.html?id=16 lists the map without any book)
	}

	for _, rec := range handRecipes {
		recipes[rec.Item] = rec
	}

	acts, err := actions(dir, nil)
	if err != nil {
		return nil, nil, err
	}
	tools := map[string]bool{boatItemID: true}
	for _, a := range acts {
		if a.Requires != "" && a.Kind != "search" {
			tools[a.Requires] = true
		}
	}
	for id := range tools {
		if it, ok := items[id]; ok && it.Category == "bidouille" {
			it.Category, it.Subcategory = "tool", ""
			items[id] = it
			log.Add(topicItems, "%s : catégorie tool (objet requis par une action ou barque)", id)
		}
	}
	if _, ok := items[boatItemID]; !ok {
		return nil, nil, fmt.Errorf("item %q not found on the wiki", boatItemID)
	}
	if _, ok := items[hammockID]; !ok {
		return nil, nil, fmt.Errorf("item %q not found on the wiki", hammockID)
	}

	finishArtefacts(items)

	outItems := make([]content.Item, 0, len(items))
	for _, id := range sortedKeys(items) {
		it := items[id]
		if it.Use != nil {
			r, ok := itemRetroIDs[id]
			if !ok {
				return nil, nil, fmt.Errorf("extract: usable item %q has no retro id: add it to itemRetroIDs in internal/extract/recipes.go (read in a capture, or a guess >= 3000 not used yet)", id)
			}
			it.RetroID, it.RetroIDSource = r.ID, r.Source
		}
		if it.Category == "camp" {
			_, hasRecipe := recipes[id]
			if b, ok := campBuildIDs[id]; ok {
				it.BuildID, it.BuildIDSource = b.ID, b.Source
			} else if hasRecipe || id == hammockID {
				return nil, nil, fmt.Errorf("extract: camp element %q has no construction id: add it to campBuildIDs in internal/extract/camp_ids.go (a guess >= %d not used yet)", id, content.BuildIDGuessMin)
			}
		}
		outItems = append(outItems, it)
	}
	outRecipes := make([]content.Recipe, 0, len(recipes))
	for _, id := range sortedKeys(recipes) {
		rec := recipes[id]
		if needs, ok := recipeRetroNeeds[id]; ok {
			log.Add(topicItems, "recette %s : ingrédients %v du rétro (wiki %v)", id, needs, rec.Needs)
			rec.Needs, rec.Source = maps.Clone(needs), "retro"
		}
		if n, ok := recipeRetroCount[id]; ok {
			log.Add(topicItems, "recette %s : lot de %d sur le rétro (wiki %d)", id, n, rec.Count)
			rec.Count, rec.Source = n, "retro"
		}
		switch q, isQuest := questRetro[id]; {
		case isQuest:
			rec.RetroID, rec.RetroIDSource = q.ID, "retro"
		case items[id].Category == "camp":
			// built from campement.html (campBuildIDs, on the item), no fabricable id
		case recipeRetroCaptured[id] != 0:
			rec.RetroID, rec.RetroIDSource = recipeRetroCaptured[id], "retro"
		default:
			n, ok := recipeRetroIDs[id]
			if !ok {
				return nil, nil, fmt.Errorf("extract: recipe %q has no fabricable id: add it to recipeRetroIDs in internal/extract/recipe_ids.go (a guess >= 5000 not used yet)", id)
			}
			rec.RetroID, rec.RetroIDSource = n, "guess"
		}
		outRecipes = append(outRecipes, rec)
	}
	return outItems, outRecipes, nil
}

func buildRecipe(r rawItem, resolve func(ingredient) string, bookIDs map[string]string, log *Log) (content.Recipe, bool) {
	rec := content.Recipe{Item: r.ID, Needs: map[string]int{}, Count: 1, Source: "wiki"}
	if r.Count > 0 {
		rec.Count = r.Count
	}
	for _, in := range r.Needs {
		id := resolve(in)
		if id == "" {
			log.Add(topicItems, "recette %s (%s) ignorée : ingrédient %q inconnu (artefact ou objet non modélisé)", r.ID, r.Page, strings.Join(in.Names, " / "))
			return rec, false
		}
		rec.Needs[id] += in.Qty
	}
	if r.BookRef != "" {
		id, ok := lookupBook(r.BookRef, bookIDs)
		if !ok {
			log.Add(topicItems, "recette %s (%s) ignorée : livre %q introuvable dans Livres.wiki", r.ID, r.Page, r.BookRef)
			return rec, false
		}
		rec.Book = id
	}
	if extra := unlockLeftover(r.BookCell, r.BookRef); r.Category == "camp" {
		// the aptitudes and the base level of a camp element are modelled (campChains): only the rest is logged
		extra = campAptitudeRe.ReplaceAllString(r.BookCell, "")
		extra = unlockLeftover(campAllLevelRe.ReplaceAllString(wikitext.PlainText(extra), ""), r.BookRef)
		if extra != "" {
			log.Add("Non modélisé", "recette %s : condition « %s » non modélisée", r.ID, extra)
		}
	} else if extra != "" {
		log.Add("Non modélisé", "recette %s : condition « %s » non modélisée", r.ID, extra)
	}
	if r.BookRef == "" {
		for _, f := range wikitext.FileLinks(r.BookCell) {
			log.Add("Non modélisé", "recette %s : débloquée par %s, non modélisé", r.ID, cleanName(stem(f)))
		}
	}
	return rec, true
}

func lookupBook(ref string, bookIDs map[string]string) (string, bool) {
	k := bookKey(ref)
	if id, ok := bookIDs[k]; ok {
		return id, true
	}
	// single-volume series are named without a number in Livres.wiki
	if id, ok := bookIDs[strings.TrimSuffix(k, " 1")]; ok {
		return id, true
	}
	return "", false
}

func unlockLeftover(cell, book string) string {
	t := wikitext.PlainText(templateRe.ReplaceAllString(cell, ""))
	t = strings.TrimSpace(strings.Replace(t, book, "", 1))
	return strings.Trim(t, " :")
}

// rowItems parses the one-row-per-item tables used by most item pages.
func rowItems(p itemPage, src string) []rawItem {
	var out []rawItem
	for _, s := range sections(src) {
		for _, table := range wikitext.Tables(s.Body) {
			if len(table) < 2 {
				continue
			}
			col := map[string]int{}
			for i, h := range table[0] {
				col[ID(wikitext.PlainText(h))] = i
			}
			needCol, ok := col["fabrication"]
			if !ok {
				needCol, ok = col["pour_fabriquer"]
			}
			if !ok {
				needCol = -1
			}
			bookCol, ok := col["se_debloque_avec"]
			if !ok {
				bookCol, ok = col["livre_necessaire"]
			}
			if !ok {
				bookCol = -1
			}
			actionCol, ok := col["nouvelle_action"]
			if !ok {
				actionCol = -1
			}
			ammoCol, ok := col["munitions"]
			if !ok {
				ammoCol = -1
			}
			for _, row := range table[1:] {
				it, ok := rowItem(p, s, row, needCol, bookCol, ammoCol, actionCol)
				if ok {
					out = append(out, it)
				}
			}
		}
	}
	return out
}

func rowItem(p itemPage, s section, row []string, needCol, bookCol, ammoCol, actionCol int) (rawItem, bool) {
	all := strings.Join(row, "\n")
	m := itemNameRe.FindStringSubmatch(all)
	if m == nil {
		return rawItem{}, false
	}
	name := wikitext.PlainText(m[1])
	it := rawItem{Page: p.Title}
	it.ID, it.Name, it.Image, it.Category, it.Source = ID(name), name, firstFile(row[0]), p.Category, "wiki"
	it.Slot = slots[p.Category]
	if p.Category == "weapon" && s.Title == "Munitions" {
		it.Slot = ""
	}
	var rest []string
	for i, c := range row {
		switch i {
		case needCol:
			it.Needs = ingredients(c)
		case bookCol:
			it.BookCell = c
			it.BookRef = bookRef(c)
		case ammoCol:
			for _, ref := range fileLinkRe.FindAllString(c, -1) {
				it.AmmoRefs = append(it.AmmoRefs, refNames(ref))
			}
		default:
			rest = append(rest, c)
		}
	}
	effect := strings.Join(rest, "\n")
	if d := durabilityRe.FindStringSubmatch(effect); d != nil {
		it.Durability = atoi(d[1])
	}
	if m := trapUsesRe.FindStringSubmatch(effect); m != nil && p.Title == "Pièges" {
		it.TrapUses = atoi(m[1])
	}
	itemStats(&it.Item, effect)
	it.WeaponType = weaponType(effect)
	if p.Category == "bidouille" || p.Category == artefact {
		it.RawUse = itemUse(effect)
	}
	if p.Category == "weapon" && s.Title != "Munitions" && (s.under("Armes à deux mains") || s.under("Armes à munition")) {
		it.TwoHanded = true
	}
	if p.Category == artefact {
		it.Needs = nil
	}
	if l := lotRe.FindStringSubmatch(all); l != nil {
		it.Count = atoi(l[1])
	}
	if p.Title == "Appâts" {
		it.Count = 3 // « Les appâts se "fabriquent" par lots de trois. »
	}
	if p.Category == "camp" {
		it.Level = campLevel(s, effect)
		if actionCol >= 0 && actionCol < len(row) {
			it.Grants = grantedAction(row[actionCol])
		}
	}
	return it, true
}

var campLevelRe = regexp.MustCompile(`''Niveau\s*(\d+)''`)

// campLevel reads a camp equipment level from its "===Niveau N===" section
// (Équipement de base) or from the italic Niveau N line of its description.
func campLevel(s section, effect string) int {
	if s.under("Équipement de base") {
		if m := levelRe.FindStringSubmatch(s.Title); m != nil {
			return atoi(m[1])
		}
	}
	if m := campLevelRe.FindStringSubmatch(effect); m != nil {
		return atoi(m[1])
	}
	return 0
}

var italicRe = regexp.MustCompile(`''(.+?)''`)

// grantedAction returns the id named by a "Nouvelle Action" cell, from its
// action icon or its italic action name. Extract resolves it against the actions.
func grantedAction(cell string) string {
	if f := firstFile(cell); f != "" {
		return ID(cleanName(stem(f)))
	}
	if m := italicRe.FindStringSubmatch(cell); m != nil {
		return ID(wikitext.PlainText(m[1]))
	}
	return ""
}

func bookRef(cell string) string {
	if m := bookLinkRe.FindStringSubmatch(cell); m != nil {
		return strings.TrimSpace(m[1])
	}
	if m := bookTextRe.FindStringSubmatch(wikitext.PlainText(cell)); m != nil {
		return strings.TrimSpace(m[1])
	}
	return ""
}

// clothes parses Vêtements.wiki, whose tables have one column per item.
func clothes(src string, log *Log) []rawItem {
	var out []rawItem
	for _, s := range sections(src) {
		ref := bookRef(strings.SplitN(s.Body, "{|", 2)[0])
		for _, table := range wikitext.Tables(s.Body) {
			if len(table) < 2 {
				continue
			}
			rows := map[string][]string{}
			for _, row := range table[1:] {
				if len(row) > 0 {
					rows[ID(wikitext.PlainText(row[0]))] = row
				}
			}
			for j := 1; j < len(table[0]); j++ {
				name := wikitext.PlainText(table[0][j])
				if name == "" {
					continue
				}
				if name == "Veste en cuir" && strings.Contains(cellAt(rows[""], j), "Pantalonours.gif") {
					log.Add("Vêtements", "colonne de pantalon intitulée \"Veste en cuir\" sur Vêtements.wiki (peau d'ours blanc) ; renommée Pantalon en peau d'ours blanc")
					name = "Pantalon en peau d'ours blanc"
				}
				it := rawItem{Page: "Vêtements", BookRef: ref}
				it.ID, it.Name, it.Category, it.Source = ID(name), name, "clothing", "wiki"
				it.Image = firstFile(cellAt(rows[""], j))
				it.Slot = ID(wikitext.PlainText(cellAt(rows["emplacement"], j)))
				switch it.Slot {
				case "pied":
					it.Slot = "pieds"
				case "arme":
					it.Category = "weapon"
				case "bouclier":
					it.Category = "shield"
				}
				if d := durabilityRe.FindStringSubmatch(cellAt(rows["effet"], j)); d != nil {
					it.Durability = atoi(d[1])
				}
				itemStats(&it.Item, cellAt(rows["effet"], j))
				it.Needs = ingredients(cellAt(rows["fabrication"], j))
				out = append(out, it)
			}
		}
	}
	return out
}

// bookItems parses Livres.wiki: one book per row, named after its section
// ("Livres d'armes" row 1 gives "Livre d'armes 1"). It also returns, for every
// item id listed under "Permet de fabriquer", the id of the book that unlocks it.
func bookItems(dir string, log *Log) (books []content.Item, ids, unlocks map[string]string, err error) {
	src, err := readPage(dir, "Livres")
	if err != nil {
		return nil, nil, nil, err
	}
	ids, unlocks = map[string]string{}, map[string]string{}
	for _, s := range sections(src) {
		if s.Level != 2 || s.Title == "Liens externes" {
			continue
		}
		series := singularFirst(s.Title)
		var rows [][]string
		for _, row := range wikitext.Table(s.Body) {
			if len(row) > 0 && len(wikitext.FileLinks(row[0])) > 0 {
				rows = append(rows, row)
			}
		}
		used := map[string]bool{}
		for i, row := range rows {
			name := series
			n := strings.TrimSpace(wikitext.PlainText(row[0]))
			if used[n] {
				log.Add("Livres", "%s : le volume %d est numéroté %s sur Livres.wiki (doublon) ; renuméroté %d", series, i+1, n, i+1)
				n = fmt.Sprint(i + 1)
			}
			used[n] = true
			if n != "" {
				name += " " + n
			} else if len(rows) > 1 {
				name += fmt.Sprintf(" %d", i+1)
			}
			b := content.Item{ID: ID(name), Name: name, Image: firstFile(row[0]), Category: "book", Source: "wiki"}
			if m := levelRe.FindStringSubmatch(row[len(row)-1]); m != nil {
				b.BookLevel = atoi(m[1])
			}
			books = append(books, b)
			ids[bookKey(name)] = b.ID
			for _, c := range row[1 : len(row)-1] {
				for _, ref := range fileLinkRe.FindAllString(c, -1) {
					for _, n := range refNames(ref) {
						unlocks[ID(n)] = b.ID
					}
				}
			}
		}
	}
	return books, ids, unlocks, nil
}

// voteBook picks the book given by most sources; ties go to the earlier source.
func voteBook(item string, sources []string, books []string, log *Log) string {
	count := map[string]int{}
	for _, b := range books {
		if b != "" {
			count[b]++
		}
	}
	best := ""
	for _, b := range books {
		if b != "" && count[b] > count[best] {
			best = b
		}
	}
	if len(count) > 1 {
		var parts []string
		for i, b := range books {
			if b != "" {
				parts = append(parts, sources[i]+" "+b)
			}
		}
		log.Add(topicItems, "%s : livres divergents (%s) ; %s retenu (majorité)", item, strings.Join(parts, ", "), best)
	}
	return best
}

func singularFirst(title string) string {
	words := strings.SplitN(title, " ", 2)
	words[0] = strings.TrimSuffix(words[0], "s")
	return strings.Join(words, " ")
}

// costRecipes parses Coût de fabrication.wiki: sections name the book series,
// "Livre N" rows the volume, then one row per item with its ingredients.
func costRecipes(dir string) ([]rawItem, error) {
	src, err := readPage(dir, "Coût de fabrication")
	if err != nil {
		return nil, err
	}
	var out []rawItem
	for _, s := range sections(src) {
		if s.Level != 2 {
			continue
		}
		series := singularFirst(s.Title)
		volume := ""
		for _, row := range wikitext.Table(s.Body) {
			if len(row) == 0 {
				continue
			}
			if m := bookNumRe.FindStringSubmatch(wikitext.PlainText(row[0])); m != nil && !strings.Contains(row[0], "<h4>") {
				volume = m[1]
				continue
			}
			m := itemNameRe.FindStringSubmatch(row[0])
			if m == nil || len(row) < 2 {
				continue
			}
			name := wikitext.PlainText(m[1])
			it := rawItem{Page: "Coût de fabrication", Needs: ingredients(row[1]), BookRef: series + " " + volume}
			it.ID, it.Name = ID(name), name
			if l := lotRe.FindStringSubmatch(row[0]); l != nil {
				it.Count = atoi(l[1])
			}
			out = append(out, it)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}
