package web

import "net/http"

// The admin routes (plan 5). Every one is behind requireUser and requireAdmin; every POST handler starts with guardPost.
func init() {
	routeGroups = append(routeGroups, func(s *server) { s.adminRoutes() })
}

func (s *server) adminRoutes() {
	admin := func(h http.HandlerFunc) http.Handler { return s.requireUser(s.requireAdmin(h)) }
	s.handle("GET /admin/{$}", admin(s.admin))
	s.handle("POST /admin/invitation", admin(s.adminInvite))
	s.handle("POST /admin/invitation/revoquer", admin(s.adminRevoke))
	s.handle("POST /admin/points", admin(s.adminPoints))
	s.handle("GET /admin/joueur", admin(s.adminJoueur))
	s.handle("POST /admin/joueur", admin(s.adminJoueurPost))
	s.handle("GET /admin/journal", admin(s.adminJournal))
	s.handle("POST /admin/recharger", admin(s.adminReload))
	s.handle("POST /admin/sauvegarde", admin(s.adminBackup))
	s.handle("POST /admin/monde/evenement", admin(s.adminWorldTrigger()))
	s.handle("POST /admin/monde/programmer", admin(s.adminWorldSchedule()))
	s.handle("POST /admin/monde/ruines", admin(s.adminWorldRuins()))
	s.handle("GET /healthz", http.HandlerFunc(s.healthz)) // no session: answers ok and the versions only
}
