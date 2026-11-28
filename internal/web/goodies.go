package web

import (
	"net/http"
	"os"
	"path/filepath"
)

// goodies.html after [J]goodies.html:267-339: « Fonds d'écran », #wallpapers > .wallpaper × 4, changeWallpaper() for
// the colours of the second one. Only the white version of the second wallpaper is captured: the link of another colour
// is shown only when its files are in assets/ (a complementary capture is needed).

type wallColour struct {
	ID, Value, Label string // id of the link, argument of changeWallpaper, text
}

// wallColours are the six colours of the capture, in its order (miniARouge shows the « rose » files).
var wallColours = []wallColour{
	{"miniABlanc", "blanc", "blanc"}, {"miniABleu", "bleu", "bleu"}, {"miniAJaune", "jaune", "jaune"},
	{"miniANoir", "noir", "noir"}, {"miniARouge", "rose", "rouge"}, {"miniAVert", "vert", "vert"},
}

type goodiesData struct {
	pageBase
	Colours []wallColour
}

// wallpaperColours lists the colours of the second wallpaper whose files are served.
func (s *server) wallpaperColours() []wallColour {
	var out []wallColour
	for _, c := range wallColours {
		dir := filepath.Join(s.cfg.Assets, "media", "7", "images", "wallpapers", "2", c.Value)
		ok := true
		for _, size := range []string{"vignette", "800x600", "1024x768", "1280x960", "1280x1024", "1600x1200"} {
			if _, err := os.Stat(filepath.Join(dir, "w02_"+c.Value+"_"+size+".jpg")); err != nil {
				ok = false
				break
			}
		}
		if ok {
			out = append(out, c)
		}
	}
	return out
}

func (s *server) goodies(w http.ResponseWriter, r *http.Request) {
	_, _, b, ok := s.socialPage(w, r)
	if !ok {
		return
	}
	s.render(w, "goodies", goodiesData{pageBase: b, Colours: s.wallpaperColours()})
}
