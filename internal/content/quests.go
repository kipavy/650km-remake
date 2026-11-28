package content

// Plan 4b owns this file.

// Quests are the quests described as step machines, read from data/quests/*.yaml (one file per quest).
type Quests struct{}

func loadQuests(dir string, c *Content) error { return nil }

func (v *validator) validateQuests() {}
