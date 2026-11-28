package config

// Plan 4b (ruins and quests) owns this file.

// RuinsConfig holds the ruins (ruins: section of config.yaml).
type RuinsConfig struct{}

func DefaultRuins() RuinsConfig { return RuinsConfig{} }

type rawRuins struct{}

func applyRuins(dst *RuinsConfig, r rawRuins, bad func(format string, args ...any)) {}
