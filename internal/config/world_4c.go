package config

// Plan 4c (tickets, Nowel, Réveil des Anciens) owns this file.

// TicketsConfig holds the scratch tickets (tickets: section of config.yaml).
type TicketsConfig struct{}

func DefaultTickets() TicketsConfig { return TicketsConfig{} }

type rawTickets struct{}

func applyTickets(dst *TicketsConfig, r rawTickets, bad func(format string, args ...any)) {}

// NowelConfig holds the Nowel season (nowel: section of config.yaml).
type NowelConfig struct{}

func DefaultNowel() NowelConfig { return NowelConfig{} }

type rawNowel struct{}

func applyNowel(dst *NowelConfig, r rawNowel, bad func(format string, args ...any)) {}

// AncientsConfig holds the Réveil des Anciens (ancients: section of config.yaml).
type AncientsConfig struct{}

func DefaultAncients() AncientsConfig { return AncientsConfig{} }

type rawAncients struct{}

func applyAncients(dst *AncientsConfig, r rawAncients, bad func(format string, args ...any)) {}
