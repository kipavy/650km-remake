package web

// Plan 4a owns this file: its routes, registered with s.handle (exact patterns) after the base routes.

func init() { routeGroups = append(routeGroups, routes4a) }

func routes4a(s *server) {}
