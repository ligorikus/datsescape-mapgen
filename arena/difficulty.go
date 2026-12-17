package arena

const (
	Mixed  = "mixed"
	Easy   = "easy"
	Normal = "normal"
	Hard   = "hard"

	Regular = "regular"
	Wide    = "wide"
	Paired  = "paired"
)

func FixedDifficulty(level string) bool {
	return level == Easy || level == Normal || level == Hard
}

func FixedGatePattern(pattern string) bool {
	return pattern == Regular || pattern == Wide || pattern == Paired
}

// Jitter is the maximum individual gate displacement in degrees before
// snapping to the lattice. Generated maps always store a concrete level.
func (cfg Config) GateJitter() int {
	switch cfg.Difficulty {
	case Easy:
		return 4
	case Normal:
		return 15
	case Hard:
		return 21
	}
	return 0
}

// GateGapBounds includes two degrees for snapping both ends of an arc.
func (cfg Config) GateGapBounds() (float64, float64) {
	if cfg.InnerThrough != 3 && cfg.InnerThrough != 4 {
		return 0, 0
	}
	switch cfg.GatePattern {
	case Wide:
		if cfg.InnerThrough == 3 {
			return 58, 222
		}
		return 43, 162
	case Paired:
		if cfg.InnerThrough == 3 {
			return 14, 231
		}
		return 14, 141
	}
	ideal := 360 / float64(cfg.InnerThrough)
	margin := float64(2*cfg.GateJitter() + 2)
	return ideal - margin, ideal + margin
}
