package content

import "fmt"

// Updates are the additions and corrections the official retro made after the wiki (news of accueil.html), read from
// data/maj.yaml (written by hand) over the files extract-wiki generates.
type Updates struct {
	Items []Item `yaml:"items"`
	// Recipes replace the recipe of the same item, or join Content.Recipes.
	Recipes []Recipe `yaml:"recipes"`
	// Remedies adds item ids to the remedies of a disease.
	Remedies map[string][]string `yaml:"remedies"`
}

// News is one entry of /jeu/accueil.html (data/news.yaml). Paragraphs are plain text.
type News struct {
	ID         int      `yaml:"id"`
	Title      string   `yaml:"title"`
	Date       string   `yaml:"date"` // 30/12/2026
	Paragraphs []string `yaml:"paragraphs"`
}

func loadUpdates(dir string, c *Content) error {
	const file = "maj.yaml"
	if err := readOptional(dir, file, &c.Updates); err != nil {
		return err
	}
	if err := addWorldItems(file, c, c.Updates.Items); err != nil {
		return err
	}
	at := make(map[string]int, len(c.Recipes))
	for i, r := range c.Recipes {
		at[r.Item] = i
	}
	for _, r := range c.Updates.Recipes {
		if i, ok := at[r.Item]; ok {
			c.Recipes[i] = r
			continue
		}
		at[r.Item] = len(c.Recipes)
		c.Recipes = append(c.Recipes, r)
	}
	for id, items := range c.Updates.Remedies {
		d, ok := c.Diseases[id]
		if !ok {
			return fmt.Errorf("%s: remedies of unknown disease %q", file, id)
		}
		d.Remedies = append(append([]string{}, d.Remedies...), items...)
		c.Diseases[id] = d
	}
	return nil
}

func loadNews(dir string, c *Content) error {
	if err := readOptional(dir, "news.yaml", &c.News); err != nil {
		return err
	}
	for i, n := range c.News {
		if n.ID < 1 || n.Title == "" || n.Date == "" || len(n.Paragraphs) == 0 || (i > 0 && n.ID >= c.News[i-1].ID) {
			return fmt.Errorf("news.yaml: #%d: incomplete, or ids not decreasing", i)
		}
	}
	return nil
}

func (v *validator) validateUpdates() {
	const file = "maj.yaml"
	for _, it := range v.c.Updates.Items {
		v.source(file, it.ID, it.Source)
	}
	for _, r := range v.c.Recipes {
		for _, q := range []string{r.Quest, r.UntilQuest} {
			if _, ok := v.c.Quests.ByID[q]; q != "" && !ok {
				v.add(file, r.Item, "unknown quest %q", q)
			}
		}
	}
}
