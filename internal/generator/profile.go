package generator

import (
	"math/rand/v2"

	"datsescape.local/mapgen/arena"
)

type gateCounts struct {
	OuterGates, OuterDeep, OuterThrough int
	MiddleOuter, MiddleOuterDeep        int
	InnerGates, InnerDeep               int
}

var presets = [...]gateCounts{
	{139, 125, 29, 32, 24, 66, 55},
	{157, 135, 43, 42, 26, 64, 52},
	{139, 121, 14, 36, 24, 64, 53},
	{141, 123, 13, 36, 23, 65, 52},
}

// TrainingConfig interpolates two presets independently for each ring.
func TrainingConfig(seed uint64) arena.Config {
	cfg := DefaultConfig()
	r := rand.New(rand.NewPCG(seed, 0))
	pair := func() (gateCounts, gateCounts, float64) {
		return presets[r.IntN(len(presets))], presets[r.IntN(len(presets))], r.Float64()
	}
	a, b, t := pair()
	mix := func(x, y int) int { return int(t*float64(x) + (1-t)*float64(y) + r.Float64()) }
	cfg.OuterGates = mix(a.OuterGates, b.OuterGates)
	cfg.OuterDeep = mix(a.OuterDeep, b.OuterDeep)
	cfg.OuterThrough = mix(a.OuterThrough, b.OuterThrough)
	a, b, t = pair()
	cfg.MiddleOuter = mix(a.MiddleOuter, b.MiddleOuter)
	cfg.MiddleOuterDeep = mix(a.MiddleOuterDeep, b.MiddleOuterDeep)
	a, b, t = pair()
	cfg.InnerGates = mix(a.InnerGates, b.InnerGates)
	cfg.InnerDeep = mix(a.InnerDeep, b.InnerDeep)
	return cfg
}
