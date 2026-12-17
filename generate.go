// Package mapgen generates and loads validated static maps for a game server.
// Generate and LoadFile both return a fully validated arena.Map.
package mapgen

import (
	"datsescape.local/mapgen/arena"
	"datsescape.local/mapgen/internal/generator"
)

// Config controls region counts, gate spacing and difficulty.
type Config = arena.Config

// Generate creates an independent, validated arena for one match.
func Generate(seed uint64, cfg Config) (arena.Map, error) {
	return generator.Build(seed, cfg)
}
