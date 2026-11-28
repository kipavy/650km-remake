package game

// Plan 4b owns this file: quests as step machines described in data.

import (
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// QuestProgress is a player's progress in one quest (State.Quests, by quest id).
type QuestProgress struct {
	Step string `json:",omitempty"` // current step id, "" before the first
	Done bool   `json:",omitempty"`
}

// cloneQuests deep-copies the quest progress; clone() of the state calls it.
func cloneQuests(m map[string]QuestProgress) map[string]QuestProgress { return cloneMap(m) }

// QuestAt reports the current step of quest id (for the Haka offers of 4a); false while the quest is not under way.
func QuestAt(s *State, id string) (step string, ok bool) { return "", false }

// questActions are the actions of the current quest steps on the player's cell.
func questActions(s *State, c *content.Content, cfg config.Config, now time.Time) []content.Action {
	return nil
}

// questActionID maps a retro id to a quest action.
func questActionID(c *content.Content, retroID int) (string, bool) { return "", false }

// doQuest performs an action of kind quest_*.
func doQuest(s *State, c *content.Content, cfg config.Config, r RNG, act content.Action, in Input, now time.Time, res *Result) error {
	return refuse("Action inconnue.")
}
