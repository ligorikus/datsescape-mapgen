package mapgen

import "datsescape.local/mapgen/internal/generator"

// DefaultConfig uses fixed gate counts and a seed-dependent difficulty.
func DefaultConfig() Config {
	return generator.DefaultConfig()
}

// TrainingConfig samples a new combination of gate counts for a seed.
func TrainingConfig(seed uint64) Config {
	return generator.TrainingConfig(seed)
}
