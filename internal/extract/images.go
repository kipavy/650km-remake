package extract

import (
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

var imageExts = []string{".gif", ".png", ".jpg"}

// itemImageFix names the archived icon of items whose file is missing and whose icon is
// not named exactly after the item (singular, trailing underscore, volume number).
var itemImageFix = map[string]string{
	"gant_gauche_en_maille": "Gant_gauche_en_maille_.gif",
	"livre_d_armes_1":       "Livre_d'arme_1.gif",
	"livre_d_armes_2":       "Livre_d'arme_2.gif",
	"livre_d_armes_3":       "Livre_d'arme_3.gif",
	"livre_d_armes_4":       "Livre_d'arme_4.gif",
	"livre_d_armes_5":       "Livre_d'arme_5.gif",
	"livre_de_poterie":      "Livre_de_poterie_1.gif",
}

// archivedImages lists the file names under the wiki images directory (a sibling of
// pages/), nil when there is none (test fixtures).
func archivedImages(dir string) map[string]bool {
	entries, err := os.ReadDir(filepath.Join(dir, "..", "..", "images"))
	if err != nil {
		return nil
	}
	have := make(map[string]bool, len(entries))
	for _, e := range entries {
		have[e.Name()] = true
	}
	return have
}

// resolveImage keeps an archived image; otherwise it falls back to the icon named after
// the entry ("Arc de chasse" -> Arc_de_chasse.gif), which the wiki uploaded for most
// objects whose numbered file (93666884.gif) was not archived. ok is false when neither exists.
func resolveImage(have map[string]bool, image, name string) (string, bool) {
	if have[image] {
		return image, true
	}
	for _, ext := range imageExts {
		if f := fileName(name) + ext; have[f] {
			return f, true
		}
	}
	return image, false
}

// stripFormat removes the invisible Unicode formatting characters (category Cf: U+200E left-to-right mark, U+200B zero-width
// space, U+FEFF byte order mark...) that the wiki leaves in some file names and that make the image URL a 404.
func stripFormat(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, s)
}

// fixImages applies resolveImage to items, resources and animals and logs the changes
// and the images still missing.
func fixImages(b *Bundle, dir string, log *Log) {
	for i := range b.Items {
		b.Items[i].Image = stripFormat(b.Items[i].Image)
	}
	for i := range b.Resources {
		b.Resources[i].Image = stripFormat(b.Resources[i].Image)
	}
	for i := range b.Animals {
		b.Animals[i].Image = stripFormat(b.Animals[i].Image)
	}
	have := archivedImages(dir)
	if have == nil {
		return
	}
	fix := func(kind, id, name string, image *string) {
		if strings.HasPrefix(*image, "media/7/") {
			return // an icon of the capture, copied under assets/media/7/ (questRetro)
		}
		f, ok := resolveImage(have, *image, name)
		switch {
		case !ok:
			log.Add("Images manquantes", "%s %s : %q absent des images archivées", kind, id, *image)
		case f != *image:
			log.Add("Images", "%s %s : %q absent des images archivées, remplacé par %s", kind, id, *image, f)
			*image = f
		}
	}
	for i := range b.Items {
		if f, ok := itemImageFix[b.Items[i].ID]; ok && have[f] && !have[b.Items[i].Image] {
			log.Add("Images", "objet %s : %q absent des images archivées, remplacé par %s (nom de fichier proche)", b.Items[i].ID, b.Items[i].Image, f)
			b.Items[i].Image = f
		}
		fix("objet", b.Items[i].ID, b.Items[i].Name, &b.Items[i].Image)
	}
	for i := range b.Resources {
		fix("ressource", b.Resources[i].ID, b.Resources[i].Name, &b.Resources[i].Image)
	}
	for i := range b.Animals {
		fix("animal", b.Animals[i].ID, b.Animals[i].Name, &b.Animals[i].Image)
	}
	// An action that Actions.wiki writes {{action|Name}} has no file: the wiki's icon named after it, when there is one
	// (Rechercher_du_vieux_tissu_pirate.gif); without one, jouer.html shows the name.
	for i := range b.Actions {
		a := &b.Actions[i]
		if a.Image != "" {
			continue
		}
		if f, ok := resolveImage(have, "", a.Name); ok {
			log.Add("Images", "action %s : icône %s (nom de l'action)", a.ID, f)
			a.Image = f
		} else {
			log.Add("Images manquantes", "action %s : pas d'icône « %s » sur le wiki", a.ID, a.Name)
		}
	}
}
