package generator

import (
	"fmt"
	"math/rand/v2"

	"datsescape.local/mapgen/arena"
)

func DefaultConfig() arena.Config {
	return arena.Config{
		Difficulty: arena.Mixed,
		OuterGates: 144, OuterDeep: 126, OuterThrough: 25,
		MiddleOuter: 36, MiddleOuterDeep: 24,
		InnerGates: 65, InnerDeep: 53, InnerThrough: 0,
		InnerRegions: 42, OuterRegions: 86,
		Newest: .795, Extra: .10, RoomsPerNode: .118, Attempts: 48,
	}
}

func checkConfig(p arena.Config) error {
	if !arena.FixedDifficulty(p.Difficulty) || !arena.FixedDifficulty(p.OuterDifficulty) {
		return fmt.Errorf("invalid inner/outer difficulty %q/%q (expected mixed, easy, normal or hard)", p.Difficulty, p.OuterDifficulty)
	}
	if !arena.FixedGatePattern(p.GatePattern) {
		return fmt.Errorf("unknown gate pattern %q (expected auto, regular, wide or paired)", p.GatePattern)
	}
	if !(p.Newest >= 0 && p.Newest <= 1 && p.Extra >= 0 && p.Extra <= 1 && p.RoomsPerNode >= 0 && p.RoomsPerNode <= .2 && p.Attempts >= 1 && p.Attempts <= 100) {
		return fmt.Errorf("invalid probabilities or attempt budget")
	}
	if !(p.InnerRegions > p.InnerThrough && p.InnerRegions <= p.InnerDeep && p.InnerDeep <= p.InnerGates && p.InnerGates <= 100 &&
		(p.InnerThrough == 3 || p.InnerThrough == 4) &&
		p.OuterRegions >= 2 && p.OuterRegions <= p.OuterDeep && p.OuterDeep <= p.OuterGates && p.OuterGates <= 200 &&
		p.OuterThrough >= 1 && p.OuterThrough < p.OuterDeep && p.MiddleOuterDeep >= 1 && p.MiddleOuterDeep <= p.MiddleOuter && p.MiddleOuter <= 100) {
		return fmt.Errorf("inconsistent region or gate counts")
	}
	return nil
}

// Choose once per seed, independently of difficulty and retry count.
// One of four equally likely draws gives three paths, the rest give four.
func innerThroughForSeed(seed uint64) int {
	if rand.New(rand.NewPCG(seed, 7)).IntN(4) == 0 {
		return 3
	}
	return 4
}

func resolveConfig(seed uint64, cfg arena.Config) arena.Config {
	if cfg.OuterDifficulty == "" {
		cfg.OuterDifficulty = cfg.Difficulty
	}
	level := func(request string, stream uint64) string {
		if request != "" && request != arena.Mixed {
			return request
		}
		levels := [...]string{arena.Easy, arena.Normal, arena.Hard}
		return levels[rand.New(rand.NewPCG(seed, stream)).IntN(len(levels))]
	}
	cfg.Difficulty = level(cfg.Difficulty, 11)
	cfg.OuterDifficulty = level(cfg.OuterDifficulty, 12)
	if cfg.InnerThrough == 0 {
		cfg.InnerThrough = innerThroughForSeed(seed)
	}
	if cfg.GatePattern == "" || cfg.GatePattern == "auto" {
		cfg.GatePattern = arena.Regular
		if cfg.Difficulty != arena.Easy {
			switch rand.New(rand.NewPCG(seed, 13)).IntN(24) {
			case 0, 1:
				cfg.GatePattern = arena.Wide
			case 2:
				cfg.GatePattern = arena.Paired
			}
		}
	}
	return cfg
}
