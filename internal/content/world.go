package content

import (
	"errors"
	"io/fs"
	"strings"
)

// WorldKindPrefixes are the action kinds of the living world (plan 4): an action whose Kind starts with one of them is
// valid, and the game hands it to the sub-plan that owns the prefix (game.worldKinds). The events and the tickets
// have no action of their own (Task 11 removed their empty prefixes event_ and ticket_).
var WorldKindPrefixes = []string{"haka_", "ruin_", "quest_", "nowel_", "ancien_", "frere_", "hina_", "citrouille_", "temple_", "regate_", "appater_", "alambic_"}

// IsWorldKind reports whether kind belongs to the living world.
func IsWorldKind(kind string) bool {
	for _, p := range WorldKindPrefixes {
		if strings.HasPrefix(kind, p) && len(kind) > len(p) {
			return true
		}
	}
	return false
}

// readOptional reads name like readYAML; a missing file leaves out untouched.
func readOptional(dir, name string, out any) error {
	if err := readYAML(dir, name, out); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// loadWorld reads the optional files of the living world, one loader per sub-plan.
func loadWorld(dir string, c *Content) []error {
	var errs []error
	for _, load := range []func(string, *Content) error{loadEvents, loadHaka, loadRuins, loadQuests, loadTickets, loadNowel, loadAncients, loadBrothers, loadPresence, loadUpdates, loadNews} {
		if err := load(dir, c); err != nil {
			errs = append(errs, err)
		}
	}
	return errs
}

// validateWorld checks the living world, one validator per sub-plan.
func (v *validator) validateWorld() {
	v.validateEvents()
	v.validateHaka()
	v.validateRuins()
	v.validateQuests()
	v.validateTickets()
	v.validateNowel()
	v.validateAncients()
	v.validateBrothers()
	v.validatePresence()
	v.validateUpdates()
}
