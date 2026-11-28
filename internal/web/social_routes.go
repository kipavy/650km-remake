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
}
