package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"km650/internal/config"
	"km650/internal/content"
	"km650/internal/game"
	"km650/internal/web"
)

// Releve is one observation made on the retro (sources/retro/releves.yaml).
type Releve struct {
	ID       string `yaml:"id"`
	Ref      string `yaml:"ref"`
	Kind     string `yaml:"kind"`
	Action   string `yaml:"action"`
	Observed []int  `yaml:"observed"`
	Expected string `yaml:"expected"`
	Key      string `yaml:"key"`
	Resource string `yaml:"resource"`
	Qty      int    `yaml:"qty"`
	Text     string `yaml:"text"`
	// chance: Successes out of Trials, against the remake's chance (config Key, or Action with its Item).
	Item      string `yaml:"item"`
	Successes int    `yaml:"successes"`
	Trials    int    `yaml:"trials"`
}

// LoadReleves reads the observations, rejecting unknown fields and kinds.
func LoadReleves(path string) ([]Releve, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var rs []Releve
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(&rs); err != nil && err != io.EOF {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	seen := map[string]bool{}
	for _, r := range rs {
		switch {
		case r.ID == "" || seen[r.ID]:
			return nil, fmt.Errorf("%s: id vide ou en double : %q", path, r.ID)
		case !map[string]bool{"action_quantity": true, "action_energy": true, "move_energy": true, "config": true, "message": true, "chance": true}[r.Kind]:
			return nil, fmt.Errorf("%s: %s: kind inconnu %q", path, r.ID, r.Kind)
		case r.Kind == "chance" && (r.Trials < 1 || r.Successes < 0 || r.Successes > r.Trials || (r.Key == "") == (r.Action == "")):
			return nil, fmt.Errorf("%s: %s: chance demande 0 <= successes <= trials, trials >= 1, et key ou action", path, r.ID)
		}
		seen[r.ID] = true
	}
	return rs, nil
}

// Gap is the result of one observation: what the retro showed, what the remake gives.
type Gap struct {
	ID, Expected, Remake string
	OK                   bool
}

// configView gives the effective value of a configuration key: the configuration file in use when it sets the key,
// else the example file, which holds the defaults (TestLoadExampleIsDefault).
type configView struct {
	file, example *yaml.Node
}

func parseYAMLFile(path string) (*yaml.Node, error) {
	if path == "" {
		return nil, nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var n yaml.Node
	if err := yaml.Unmarshal(b, &n); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &n, nil
}

// lookup follows a dotted key in a YAML document.
func lookup(doc *yaml.Node, key string) (*yaml.Node, bool) {
	if doc == nil {
		return nil, false
	}
	n := doc
	if n.Kind == yaml.DocumentNode && len(n.Content) == 1 {
		n = n.Content[0]
	}
	for _, part := range strings.Split(key, ".") {
		if n.Kind != yaml.MappingNode {
			return nil, false
		}
		var next *yaml.Node
		for i := 0; i+1 < len(n.Content); i += 2 {
			if n.Content[i].Value == part {
				next = n.Content[i+1]
			}
		}
		if next == nil {
			return nil, false
		}
		n = next
	}
	return n, true
}

// render prints a YAML value on one line ("1h", "[1, 5]", "{faim: 2}").
func render(n *yaml.Node) string {
	switch n.Kind {
	case yaml.ScalarNode:
		return n.Value
	case yaml.SequenceNode:
		var parts []string
		for _, c := range n.Content {
			parts = append(parts, render(c))
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case yaml.MappingNode:
		var parts []string
		for i := 0; i+1 < len(n.Content); i += 2 {
			parts = append(parts, n.Content[i].Value+": "+render(n.Content[i+1]))
		}
		return "{" + strings.Join(parts, ", ") + "}"
	}
	return ""
}

func (v configView) value(key string) (string, bool) {
	if n, ok := lookup(v.file, key); ok {
		return render(n), true
	}
	if n, ok := lookup(v.example, key); ok {
		return render(n), true
	}
	return "", false
}

// guessRe marks an estimated value in config.example.yaml: "guess" or "guesses" as a word of the comment.
var guessRe = regexp.MustCompile(`\bguess(es)?\b`)

// GuessKeys parses config.example.yaml line by line and returns, sorted, the leaf keys marked as estimated: a key
// whose comment, or the comment of one of its parents, says guess.
func GuessKeys(example []byte) []string {
	type level struct {
		indent int
		key    string
		guess  bool
	}
	var stack []level
	var out []string
	keyRe := regexp.MustCompile(`^(\s*)([A-Za-z0-9_]+):(.*)$`)
	sc := bufio.NewScanner(bytes.NewReader(example))
	for sc.Scan() {
		m := keyRe.FindStringSubmatch(sc.Text())
		if m == nil {
			continue // blank, comment-only or list lines
		}
		indent, key, rest := len(m[1]), m[2], m[3]
		value, comment, _ := strings.Cut(rest, "#")
		for len(stack) > 0 && stack[len(stack)-1].indent >= indent {
			stack = stack[:len(stack)-1]
		}
		guess := guessRe.MatchString(comment)
		path := key
		if len(stack) > 0 {
			guess = guess || stack[len(stack)-1].guess
			path = stack[len(stack)-1].key + "." + key
		}
		stack = append(stack, level{indent, path, guess})
		if guess && strings.TrimSpace(value) != "" {
			out = append(out, path)
		}
	}
	sort.Strings(out)
	return out
}

// CheckReleves compares the observations with the content and the configuration.
func CheckReleves(rs []Releve, c *content.Content, cfg config.Config, cv configView) []Gap {
	var out []Gap
	for _, r := range rs {
		g := Gap{ID: r.ID}
		switch r.Kind {
		case "action_quantity":
			g.Expected = "observé " + joinInts(r.Observed)
			act, ok := c.Actions[r.Action]
			if !ok {
				g.Remake = "action inconnue " + r.Action
				break
			}
			lo, hi, ok := game.QuantityRange(cfg, act)
			if !ok {
				g.Remake = "aucune quantité"
				break
			}
			g.Remake = fmt.Sprintf("%d–%d", lo, hi)
			g.OK = true
			for _, v := range r.Observed {
				if v < lo || v > hi {
					g.OK = false
				}
			}
		case "action_energy", "move_energy":
			id := r.Action
			if r.Kind == "move_energy" {
				id = "se_deplacer"
			}
			g.Expected = r.Expected + " %"
			act, ok := c.Actions[id]
			if !ok {
				g.Remake = "action inconnue " + id
				break
			}
			g.Remake = strconv.Itoa(act.Energy) + " %"
			g.OK = strconv.Itoa(act.Energy) == r.Expected
		case "config":
			g.Expected = r.Key + " = " + r.Expected
			v, ok := cv.value(r.Key)
			if !ok {
				g.Remake = r.Key + " absente"
				break
			}
			g.Remake = r.Key + " = " + v
			g.OK = v == r.Expected
		case "chance":
			lo, hi := wilson(r.Successes, r.Trials)
			g.Expected = fmt.Sprintf("%d sur %d (%.3f, IC 95 %% %.3f–%.3f)", r.Successes, r.Trials, float64(r.Successes)/float64(r.Trials), lo, hi)
			p, what, ok := remakeChance(r, c, cfg, cv)
			if !ok {
				g.Remake = what
				break
			}
			g.Remake = fmt.Sprintf("%s = %.3f", what, p)
			g.OK = p >= lo-1e-9 && p <= hi+1e-9
		case "message":
			g.Expected = "« " + r.Text + " »"
			text, err := web.GainText(r.Qty, game.Name(c, r.Resource))
			if err != nil {
				g.Remake = err.Error()
				break
			}
			g.Remake = "« " + text + " »"
			g.OK = strings.Contains(text, r.Text)
		}
		out = append(out, g)
	}
	// the gaps first, then by id
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].OK != out[j].OK {
			return !out[i].OK
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// wilson is the 95 % Wilson score interval of k successes out of n.
func wilson(k, n int) (lo, hi float64) {
	const z = 1.96
	p, nf := float64(k)/float64(n), float64(n)
	d := 1 + z*z/nf
	mid := (p + z*z/(2*nf)) / d
	half := z * math.Sqrt(p*(1-p)/nf+z*z/(4*nf*nf)) / d
	return max(mid-half, 0), min(mid+half, 1)
}

// remakeChance is the success chance the remake gives to what a chance observation counts: a configuration key, rod
// fishing with r.Item at 0 aptitude, a gather action that may fail, or a search, which finds nothing yet.
func remakeChance(r Releve, c *content.Content, cfg config.Config, cv configView) (float64, string, bool) {
	if r.Key != "" {
		v, ok := cv.value(r.Key)
		if !ok {
			return 0, r.Key + " absente", false
		}
		p, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return 0, r.Key + " = " + v + " (pas un nombre)", false
		}
		return p, r.Key, true
	}
	act, ok := c.Actions[r.Action]
	if !ok {
		return 0, "action inconnue " + r.Action, false
	}
	switch act.Kind {
	case "fish":
		if _, ok := c.Items[r.Item]; !ok {
			return 0, "objet inconnu " + r.Item, false
		}
		return game.FishChance(&game.State{}, c, cfg, r.Item), act.ID + " avec " + r.Item, true
	case "gather":
		return 1 - act.Fail, act.ID + " (1 − fail)", true
	case "search":
		return 0, act.ID + " (ne trouve rien)", true
	}
	return 0, "chance non calculée pour " + act.Kind, false
}

func joinInts(v []int) string {
	s := make([]string, len(v))
	for i, n := range v {
		s[i] = strconv.Itoa(n)
	}
	return strings.Join(s, ", ")
}

// joueurLine is one line of the autonomous player's log.jsonl that this report reads; other lines are skipped.
type joueurLine struct {
	Action       string `json:"action"`
	Gain         *int   `json:"gain"`
	EnergyBefore *int   `json:"energy_before"`
	EnergyAfter  *int   `json:"energy_after"`
}

// LogStats counts the observations of a log.jsonl and those out of the remake's range or cost.
type LogStats struct {
	Observations, OutOfRange int
	PerAction                map[string][2]int // action id -> observations, out of range
}

// ReadJoueurLog turns each line {action, gain, energy_before, energy_after} into observations: the gain against
// the quantity range of the action, the energy spent against its cost (lines where the energy rose, a regeneration
// tick, are not checked for the cost). The action is matched by id, else by name.
func ReadJoueurLog(r io.Reader, c *content.Content, cfg config.Config) (LogStats, error) {
	byName := map[string]content.Action{}
	for _, a := range c.Actions {
		byName[strings.ToLower(a.Name)] = a
	}
	st := LogStats{PerAction: map[string][2]int{}}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		var l joueurLine
		if json.Unmarshal(sc.Bytes(), &l) != nil || l.Action == "" {
			continue
		}
		act, ok := c.Actions[l.Action]
		if !ok {
			if act, ok = byName[strings.ToLower(l.Action)]; !ok {
				continue
			}
		}
		count := func(bad bool) {
			st.Observations++
			p := st.PerAction[act.ID]
			p[0]++
			if bad {
				st.OutOfRange++
				p[1]++
			}
			st.PerAction[act.ID] = p
		}
		if l.Gain != nil {
			if lo, hi, ok := game.QuantityRange(cfg, act); ok {
				count(*l.Gain < lo || *l.Gain > hi)
			}
		}
		if l.EnergyBefore != nil && l.EnergyAfter != nil && *l.EnergyAfter <= *l.EnergyBefore {
			count(*l.EnergyBefore-*l.EnergyAfter != act.Energy)
		}
	}
	return st, sc.Err()
}
