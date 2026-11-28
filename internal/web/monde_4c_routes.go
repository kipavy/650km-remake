package web

// Plan 4c owns this file: its routes, registered with s.handle (exact patterns) after the base routes.

import "net/http"

func init() { routeGroups = append(routeGroups, routes4c) }

func routes4c(s *server) {
	// extras.html is reachable in a coma (retro capture 2026-11-28-coma), like the shop: requireUser, no comaGuard.
	s.handle("GET /jeu/extras.html", s.requireUser(http.HandlerFunc(s.extras)))
	s.handle("GET /jeu/gratter_ticket.html", s.requireUser(http.HandlerFunc(s.gratterTicket)))
	s.handle("GET /jeu/devotions.html", s.jeuPage(http.HandlerFunc(s.devotions)))
}
