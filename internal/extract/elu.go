package extract

import (
	"km650/internal/content"
)

// The room of the élu, in the ruins of Inaho (Salles des ruines.wiki « Salle de l'élu » and « Salle de l'ocarina », La quête
// de l'élu légendaire.wiki). The plan of Inaho has no room for the ocarina: its harp is in the same room here (guess), once
// the player holds the ocarina.

var chosenClothes = []string{"bonnet_de_l_elu", "veste_de_l_elu", "pantalon_de_l_elu", "gant_droit_de_l_elu", "gant_gauche_de_l_elu", "bottes_de_l_elu"}

const chosenRoom = "Salle de l'élu"

func chosenRoomActions(old []content.RuinAction) []content.RuinAction {
	take := old[0] // the three sanctions, read in the page
	take.Name, take.Source = "Tenter de prendre l'ocarina", "wiki"
	take.Image = "Ocarina.gif"
	for _, id := range chosenClothes {
		take.Outcomes = append(take.Outcomes, content.RuinOutcome{Give: map[string]int{id: 1}, Text: "Un vêtement de l'élu", Source: "wiki"})
	}
	take.Outcomes = append(take.Outcomes, content.RuinOutcome{Give: map[string]int{content.Ocarina: 1}, Worn: chosenClothes,
		Text: "L'ocarina (nécessite la tenue entière de l'élu équipée)", Source: "wiki"})
	out := []content.RuinAction{take}
	for _, n := range []struct{ note, name, image string }{
		{"R", "Jouer une note courte et aiguë", "Note_rouge.gif"}, {"V", "Jouer une note courte et grave", "Note_vert.gif"},
		{"B", "Jouer une note longue et aiguë", "Note_bleue.gif"}, {"J", "Jouer une note longue et grave", "Note_jaune.gif"},
	} {
		lost := map[string]int{content.Ocarina: 1}
		out = append(out, content.RuinAction{Name: n.name, Image: n.image, Note: n.note, Source: "wiki", Outcomes: []content.RuinOutcome{ // a wrong note
			{Lose: lost, Vitals: map[content.Vital]int{content.Sante: -30}, Give: map[string]int{"alcool": 1}, Text: "Le son horrible qui est sorti de l'ocarina l'a détruit.", Source: "wiki"},
			{Lose: lost, Vitals: map[content.Vital]int{content.Sante: -30}, Give: map[string]int{"pansement": 1}, Text: "Le son horrible qui est sorti de l'ocarina l'a détruit.", Source: "wiki"},
			{Lose: lost, Vitals: map[content.Vital]int{content.Sante: -30}, Give: map[string]int{"touillette_a_cafe": 1}, Text: "Le son horrible qui est sorti de l'ocarina l'a détruit.", Source: "wiki"},
			{Lose: lost, Vitals: map[content.Vital]int{content.Sante: -60}, WearAll: 6, Text: "Les cristaux éclatent en milliers de petits morceaux bien tranchants.", Source: "wiki"},
			{Lose: lost, Vitals: map[content.Vital]int{content.Hygiene: -100}, WearAll: 4, Text: "L'ocarina s'est détruit.", Source: "wiki"},
			{Lose: lost, Text: "La mélodie commençait bien mais n'est pas arrivée à son terme.", Source: "wiki"},
		}})
	}
	return out
}
