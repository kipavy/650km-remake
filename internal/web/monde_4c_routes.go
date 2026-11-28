package web

// Plan 4c owns this file: its routes, registered with s.handle (exact patterns) after the base routes.

func init() { routeGroups = append(routeGroups, routes4c) }

func routes4c(s *server) {}
