package web

// Plan 4b owns this file: its routes, registered with s.handle (exact patterns) after the base routes.

func init() { routeGroups = append(routeGroups, routes4b) }

func routes4b(s *server) {}
