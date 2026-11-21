// Package content defines the game-content model loaded from YAML under data/.
package content

import (
	"fmt"
	"strings"
)

type Vital string

const (
	Faim    Vital = "faim"
	Soif    Vital = "soif"
	Hygiene Vital = "hygiene"
	Sante   Vital = "sante"
	Energie Vital = "energie"
)

type Resource struct {
	ID          string        `yaml:"id"`
	Name        string        `yaml:"name"`
	Image       string        `yaml:"image"`
	Consumable  bool          `yaml:"consumable"`
	SpoilPerDay int           `yaml:"spoil_per_day"`
	Eat         map[Vital]int `yaml:"eat"`
	Source      string        `yaml:"source"`
}

type Terrain struct {
	ID          string   `yaml:"id"`
	Name        string   `yaml:"name"`
	Color       string   `yaml:"color"`
	Banner      string   `yaml:"banner"`
	Image       string   `yaml:"image,omitempty"` // tile icon
	Marine      bool     `yaml:"marine"`
	CampAllowed bool     `yaml:"camp_allowed"`
	Actions     []string `yaml:"actions"`
	Animals     []string `yaml:"animals"`
	Source      string   `yaml:"source"`
}

type Island struct {
	ID       string            `yaml:"id"`
	Name     string            `yaml:"name"`
	Start    bool              `yaml:"start"`
	Grid     [9][9]string      `yaml:"grid"`
	Special  map[string]string `yaml:"special"`
	MapImage string            `yaml:"map_image,omitempty"`
	MapGrid  MapGrid           `yaml:"map_grid,omitempty"`
	Source   string            `yaml:"source"`
}

// MapGrid locates the 9x9 grid on an island map image, in image pixels.
type MapGrid struct {
	X      float64 `yaml:"x"`
	Y      float64 `yaml:"y"`
	Cell   float64 `yaml:"cell"`
	Width  int     `yaml:"width"`
	Height int     `yaml:"height"`
}

type Action struct {
	ID       string `yaml:"id"`
	Name     string `yaml:"name"`
	Image    string `yaml:"image"`
	Kind     string `yaml:"kind"`
	Energy   int    `yaml:"energy"`
	Yields   string `yaml:"yields"`
	Quantity string `yaml:"quantity"`
	Requires string `yaml:"requires"`
	CampOnly bool   `yaml:"camp_only"`
	Vital    Vital  `yaml:"vital"`
	Min      int    `yaml:"min"`
	Max      int    `yaml:"max"`
	Source   string `yaml:"source"`
}

type Item struct {
	ID         string `yaml:"id"`
	Name       string `yaml:"name"`
	Image      string `yaml:"image"`
	Category   string `yaml:"category"`
	Slot       string `yaml:"slot"`
	Durability int    `yaml:"durability"`
	BookLevel  int    `yaml:"book_level"`
	Source     string `yaml:"source"`
}

type Recipe struct {
	Item   string         `yaml:"item"`
	Book   string         `yaml:"book"`
	Needs  map[string]int `yaml:"needs"`
	Count  int            `yaml:"count"`
	Source string         `yaml:"source"`
}

type Objective struct {
	Kind   string `yaml:"kind"`
	Target string `yaml:"target"`
	Count  int    `yaml:"count"`
}

type Level struct {
	N          int         `yaml:"n"`
	Objectives []Objective `yaml:"objectives"`
	Source     string      `yaml:"source"`
}

type Aptitude struct {
	ID               string `yaml:"id"`
	Name             string `yaml:"name"`
	Max              int    `yaml:"max"`
	RequiresAptitude string `yaml:"requires_aptitude"`
	RequiresPoints   int    `yaml:"requires_points"`
	Source           string `yaml:"source"`
}

type Content struct {
	Resources map[string]Resource
	Terrains  map[string]Terrain
	Islands   map[string]Island
	Actions   map[string]Action
	Items     map[string]Item
	Recipes   []Recipe
	Levels    []Level
	Aptitudes map[string]Aptitude
}

// CellLabel returns the label of a grid cell, e.g. (3,3) -> "D4".
func CellLabel(row, col int) string {
	return fmt.Sprintf("%c%d", 'A'+row, col+1)
}

// ParseCell parses a label such as "D4" into zero-based row and column.
func ParseCell(label string) (row, col int, err error) {
	label = strings.TrimSpace(label)
	if len(label) != 2 || label[0] < 'A' || label[0] > 'I' || label[1] < '1' || label[1] > '9' {
		return 0, 0, fmt.Errorf("invalid cell label %q", label)
	}
	return int(label[0] - 'A'), int(label[1] - '1'), nil
}
