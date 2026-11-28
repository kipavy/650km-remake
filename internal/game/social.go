package game

import "time"

// Values of the social pages, each with its source (docs/research/2026-11-27-mecaniques.md §11, forum:46409, refonte of
// the friends of 01/10/2008, and the capture of the retro of 2026-11-28).

// MessageBoxCap is the size of a mailbox: « Messages stockés : 0/50 » ([J]messagerie.html:281); the automatic messages
// are not sent to a box of 50 messages or more (forum:46409).
const MessageBoxCap = 50

// AppelALAide is the aptitude that raises the number of friends and the chance to find survivors (Aptitudes.wiki:27-30).
const AppelALAide = "appel_a_l_aide"

const (
	// MinFriends and MaxFriendsCap bound the number of friends: « 1/3 amis » at the displayed level 0 ([J]amis.html:286),
	// at most 300 (forum:46409, mécaniques §11).
	MinFriends    = 3
	MaxFriendsCap = 300
	// MaxStars is the best rank of a friend: 5 étoiles … 1 étoile, Nouveau = 0 ([J]amis.html:291-297).
	MaxStars = 5
)

// MaxFriends is displayed level × Appel à l'aide / 10, between MinFriends and MaxFriendsCap (Aptitudes.wiki:30,
// forum:46409). The displayed level is Level-1 (plan 3b).
func MaxFriends(s *State) int {
	n := max(s.Level-1, 0) * s.Aptitudes[AppelALAide] / 10
	return min(max(n, MinFriends), MaxFriendsCap)
}

// SurvivorWindow is how recently a player passing by must have played to be found (guess: « présent dans les dernières
// 24 h » of mécaniques §11, approximated by the last change of his state).
const SurvivorWindow = 24 * time.Hour

// SurvivorTerrains are the cells where a player passing by can be found: crash sites and ruins (mécaniques §11).
var SurvivorTerrains = map[string]bool{"site_de_crash": true, "ruine": true}

// SurvivorChance is the probability that « Chercher des survivants » finds a player passing by on the island
// (guess: 0,05 + 0,01 × Appel à l'aide, mécaniques §11).
func SurvivorChance(appel int) float64 { return 0.05 + 0.01*float64(appel) }
