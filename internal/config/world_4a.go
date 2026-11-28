package config

// Plan 4a (events and Pirogue de Haka) owns this file.

// EventsConfig holds the daily events (events: section of config.yaml).
type EventsConfig struct{}

func DefaultEvents() EventsConfig { return EventsConfig{} }

type rawEvents struct{}

func applyEvents(dst *EventsConfig, r rawEvents, bad func(format string, args ...any)) {}

// HakaConfig holds the Pirogue de Haka (haka: section of config.yaml).
type HakaConfig struct{}

func DefaultHaka() HakaConfig { return HakaConfig{} }

type rawHaka struct{}

func applyHaka(dst *HakaConfig, r rawHaka, bad func(format string, args ...any)) {}
