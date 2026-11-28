package web

import "net/http"

// Routes of the social plan (docs/superpowers/plans/2026-11-28-plan3-social.md). A GET that changes something refuses
// cross-site requests (sameOriginOnly); every POST checks the CSRF token (guardPost).
func init() { routeGroups = append(routeGroups, (*server).socialRoutes) }

func (s *server) socialRoutes() {
	// messagerie
	s.handle("GET /jeu/messagerie.html", s.jeuPage(http.HandlerFunc(s.messagerie)))
	s.handle("GET /jeu/lire_message.html", s.requireUser(sameOriginOnly(s.comaGuard(http.HandlerFunc(s.lireMessage)))))
	s.handle("GET /jeu/ecrire_message.html", s.jeuPage(http.HandlerFunc(s.ecrireMessage)))
	s.handle("POST /jeu/ecrire_message.html", s.requireUser(http.HandlerFunc(s.ecrireMessagePost)))
	s.handle("POST /jeu/supprimer_message.html", s.requireUser(http.HandlerFunc(s.supprimerMessage)))

	// amis, liste noire, trouver un ami, invitations
	s.handle("GET /jeu/amis.html", s.jeuPage(http.HandlerFunc(s.amis)))
	s.handle("POST /jeu/amis.html", s.requireUser(http.HandlerFunc(s.amisPost)))
	s.handle("GET /jeu/supprimer_ami.html", s.requireUser(sameOriginOnly(http.HandlerFunc(s.supprimerAmi))))
	s.handle("GET /jeu/liste_noire.html", s.jeuPage(http.HandlerFunc(s.listeNoire)))
	s.handle("POST /jeu/liste_noire.html", s.requireUser(http.HandlerFunc(s.listeNoirePost)))
	s.handle("GET /jeu/supprimer_liste_noire.html", s.requireUser(sameOriginOnly(http.HandlerFunc(s.supprimerListeNoire))))
	s.handle("GET /jeu/trouver_ami.html", s.jeuPage(http.HandlerFunc(s.trouverAmi)))
	s.handle("POST /jeu/trouver_ami.html", s.jeuPage(http.HandlerFunc(s.trouverAmi)))
	s.handle("POST /jeu/inviter_ami.html", s.requireUser(http.HandlerFunc(s.inviterAmi)))
	s.handle("POST /jeu/invitation.html", s.requireUser(http.HandlerFunc(s.invitation)))

	// trocs
	s.handle("GET /jeu/trocs.html", s.jeuPage(http.HandlerFunc(s.trocs)))
	s.handle("GET /jeu/troc.html", s.jeuPage(http.HandlerFunc(s.troc)))
	s.handle("POST /jeu/troc.html", s.requireUser(http.HandlerFunc(s.trocPost)))
	s.handle("GET /jeu/proposer_troc.html", s.jeuPage(http.HandlerFunc(s.proposerTroc)))
	s.handle("POST /jeu/proposer_troc.html", s.requireUser(http.HandlerFunc(s.proposerTrocPost)))

	// profil, correcteur de compte, options
	s.handle("GET /jeu/profil.html", s.jeuPage(http.HandlerFunc(s.profil)))
	s.handle("POST /jeu/profil.html", s.requireUser(http.HandlerFunc(s.profilPost)))
	s.handle("GET /jeu/reparer_compte.html", s.requireUser(sameOriginOnly(http.HandlerFunc(s.reparerCompte))))
	s.handle("GET /jeu/vider_cache.html", s.requireUser(sameOriginOnly(http.HandlerFunc(s.reparerCompte))))
	s.handle("GET /jeu/options.html", s.requireUser(http.HandlerFunc(s.options)))
	s.handle("POST /jeu/options.html", s.requireUser(http.HandlerFunc(s.optionsPost)))

	// fonds d'écran
	s.handle("GET /jeu/goodies.html", s.jeuPage(http.HandlerFunc(s.goodies)))
}
