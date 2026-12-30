package extract

// Plan 4b owns this file.

import (
	"bytes"
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"km650/internal/content"
)

// The quests are hand-read from their wiki pages (quests/<id>.yaml, plan 4: « les étapes sont relues à la main »); this
// step checks them against the wiki and the content, gives the actions their retro ids and writes quests/<id>.yaml.
//
//go:embed quests/*.yaml
var questFiles embed.FS

// questRetroIDMin is the first guessed retro id of a quest action (plan 4b: 4000-4999).
const questRetroIDMin = 4000

// extractQuests extracts the skeleton of the quests -> quests/*.yaml.
func extractQuests(dir string, b *Bundle, log *Log) error {
	if b.Files == nil {
		b.Files = map[string]any{}
	}
	names, err := fs.Glob(questFiles, "quests/*.yaml")
	if err != nil {
		return err
	}
	sort.Strings(names)
	known := map[string]bool{}
	for _, it := range b.Items {
		known[it.ID] = true
	}
	for _, r := range b.Resources {
		known[r.ID] = true
	}
	for _, name := range sortedKeys(b.Files) { // items of the other sub-plans (4a)
		for _, it := range worldFileItems(b.Files[name]) {
			known[it.ID] = true
		}
	}
	have := archivedImages(dir)
	next := questRetroIDMin
	for _, name := range names {
		raw, err := questFiles.ReadFile(name)
		if err != nil {
			return err
		}
		var q content.Quest
		dec := yaml.NewDecoder(bytes.NewReader(raw))
		dec.KnownFields(true)
		if err := dec.Decode(&q); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if want := strings.TrimSuffix(strings.TrimPrefix(name, "quests/"), ".yaml"); q.ID != want || (q.ID != ID(q.Page) && (q.Page != "" || q.Source != "forum")) {
			return fmt.Errorf("%s: id %q, want the file name and the id of the page %q", name, q.ID, q.Page)
		}
		if _, err := readPage(dir, q.Page); err != nil && q.Page != "" {
			return fmt.Errorf("%s: wiki page: %w", name, err)
		}
		for i := range q.Steps {
			st := &q.Steps[i]
			for _, m := range []map[string]int{st.Needs, st.Consumes, st.ConsumesPerLevel, st.Gives, st.RepeatUntil} {
				for id := range m {
					if !known[id] {
						return fmt.Errorf("%s: step %s: unknown item or resource %q", name, st.ID, id)
					}
				}
			}
			if st.Find {
				continue
			}
			st.Action.RetroID, st.Action.RetroIDSource = next, "guess"
			next++ // also for a step seen on the retro: the guessed ids of the other steps stay
			if r, ok := retroQuestActions[q.ID+"/"+st.ID]; ok {
				log.Add("Valeurs observées (retro)", "%s / %s : « %s », a#%d (%s ; wiki : « %s »)", q.Name, st.ID, r.Name, r.RetroID, r.Note, st.Action.Name)
				st.Action.Name, st.Action.RetroID, st.Action.RetroIDSource = r.Name, r.RetroID, "retro"
			}
			if img := st.Action.Image; img != "" && have != nil {
				f, ok := resolveImage(have, stripFormat(strings.ReplaceAll(img, " ", "_")), st.Action.Name)
				if !ok {
					log.Add("Quêtes : icônes absentes", "%s / %s : %s", q.Name, st.Action.Name, img)
					f = ""
				}
				st.Action.Image = f
			}
		}
		b.Files["quests/"+q.ID+".yaml"] = q
	}
	if next > 5000 {
		return fmt.Errorf("quests: %d actions overflow the 4000-4999 retro ids", next-questRetroIDMin)
	}
	return nil
}
