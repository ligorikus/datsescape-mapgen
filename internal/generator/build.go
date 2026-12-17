// Package generator builds the maze from a seed and checks the resulting
// terrain against the planned region connections.
package generator

import (
	"fmt"
	"math/rand/v2"
	"slices"

	"datsescape.local/mapgen/arena"
	"datsescape.local/mapgen/internal/validation"
)

// Build resolves the profile once. Each attempt gets its own random
// streams, so rejections never change the selected difficulty or gate count.
func Build(seed uint64, cfg arena.Config) (arena.Map, error) {
	cfg = resolveConfig(seed, cfg)
	if err := checkConfig(cfg); err != nil {
		return arena.Map{}, err
	}
	var lastErr error
	for attempt := 1; attempt <= cfg.Attempts; attempt++ {
		m, err := buildAttempt(seed, cfg, attempt)
		if err == nil {
			return m, nil
		}
		lastErr = err
	}
	return arena.Map{}, fmt.Errorf("seed %d after %d attempts: %w", seed, cfg.Attempts, lastErr)
}

// buildAttempt places entrances, reserves routes to the exit, fills the remaining
// regions and finally checks the grid a server will actually receive.
func buildAttempt(seed uint64, cfg arena.Config, attempt int) (arena.Map, error) {
	var m arena.Map
	rng := func(stage uint64) *rand.Rand { return rand.New(rand.NewPCG(seed, uint64(attempt)<<32|stage)) }

	// Each numeric stream is part of the seeded map format. The winding
	// profile is fixed for the seed, even if a placement needs a retry.
	g := layout()
	f := forest{
		geometry:   g,
		difficulty: cfg.Difficulty,
		grid:       slices.Clone(g.base),
		owner:      make([]int, len(g.nodes)),
	}
	winding := rand.New(rand.NewPCG(seed, 14))
	f.innerRoots(cfg, rng(1), winding)
	f.roots = append(f.roots, g.outer.roots(cfg.OuterRegions, rng(2))...)

	// Exit routes must be reserved before any decoy region can grow.
	f.reserveTunnels(rng(8))
	if !f.claimRoots() || !f.carveTunnels(rng(9)) || !f.growRegions(rng(3)) {
		return m, fmt.Errorf("conflicting roots or enclosed nodes")
	}
	if !f.placeGates(cfg, rng(4)) {
		return m, fmt.Errorf("cannot allocate gates")
	}
	f.carveCorridors(cfg, rng(5))
	f.placeRooms(cfg, rng(6))
	f.carvePocket(rng(10))

	m = arena.Map{
		Seed: seed, Attempt: attempt, Config: cfg,
		Tiles:    f.grid,
		Spawns:   cloneSpawns(g.spawns),
		Inactive: slices.Clone(g.inactive),
	}
	topology, err := validation.Check(m)
	if err != nil {
		return arena.Map{}, err
	}
	return m, f.checkConnections(topology)
}
