package generator

import (
	"bytes"
	"math/rand/v2"
	"testing"

	"datsescape.local/mapgen/arena"
	"datsescape.local/mapgen/internal/validation"
)

func TestLateralRuns(t *testing.T) {
	for _, winding := range []bool{false, true} {
		checkLateralRuns(t, winding)
	}
}

func checkLateralRuns(t *testing.T, winding bool) {
	t.Helper()
	rng := rand.New(rand.NewPCG(42, 0))
	for budget := 6; budget <= 11; budget++ {
		for across := 0; across <= 35; across++ {
			for forward := 20; forward <= 42; forward++ {
				runs := lateralRuns(across, forward, budget, winding, rng)
				var net, back, changes, previous, last int
				for i, n := range runs {
					net += n
					if n == 0 {
						continue
					}
					if n < 0 {
						back -= n
					}
					if n*previous < 0 {
						if i-last < 2 {
							t.Fatalf("no straight section before reversal at %d: %v", i, runs)
						}
						changes++
					}
					previous, last = n, i
				}
				if net != across || back != budget || changes < 2 || changes > 4 ||
					len(runs) != forward || runs[forward-1] != 0 {
					t.Fatalf("across=%d forward=%d budget=%d: %v", across, forward, budget, runs)
				}
			}
		}
	}
}

func TestAutomaticInnerThrough(t *testing.T) {
	const seeds = 10000
	var three int
	for seed := uint64(0); seed < seeds; seed++ {
		switch n := innerThroughForSeed(seed); n {
		case 3:
			three++
		case 4:
		default:
			t.Fatalf("seed %d: unexpected through count %d", seed, n)
		}
	}
	if three < seeds*24/100 || three > seeds*26/100 {
		t.Fatalf("expected about 25%% three-path maps, got %d of %d", three, seeds)
	}
}

func TestAutomaticProfiles(t *testing.T) {
	variants := map[string]int{}
	levels := map[[2]string]int{}
	for seed := uint64(0); seed < 10000; seed++ {
		cfg := resolveConfig(seed, DefaultConfig())
		variants[cfg.GatePattern]++
		levels[[2]string{cfg.Difficulty, cfg.OuterDifficulty}]++
		if cfg.Difficulty == arena.Easy && cfg.GatePattern != arena.Regular {
			t.Fatal("unexpected automatic spacing on easy map", cfg)
		}
	}
	if len(levels) != 9 || variants[arena.Regular] < 9000 ||
		variants[arena.Wide] < 450 || variants[arena.Paired] < 200 {
		t.Fatalf("unexpected profile mix: %v, %v", levels, variants)
	}
}

func TestGatePatterns(t *testing.T) {
	for _, through := range []int{3, 4} {
		for _, pattern := range []string{arena.Regular, arena.Wide, arena.Paired} {
			cfg := TrainingConfig(42)
			cfg.Difficulty, cfg.InnerThrough, cfg.GatePattern = arena.Easy, through, pattern
			m, err := Build(42, cfg)
			if err != nil {
				t.Fatal(pattern, through, err)
			}
			if m.Config.InnerThrough != through || m.Config.GatePattern != pattern {
				t.Fatal("explicit gate settings changed")
			}
			m.Config.GatePattern = arena.Regular
			if _, err := validation.Check(m); (err == nil) != (pattern == arena.Regular) {
				t.Fatalf("unexpected regular validation for %s: %v", pattern, err)
			}
		}
	}
}

func checkedTopology(t *testing.T, m arena.Map) validation.Topology {
	t.Helper()
	topo, err := validation.Check(m)
	if err != nil {
		t.Fatal(err)
	}
	return topo
}

// Adding rooms and loops must preserve every region boundary and exit route.
func TestRoomsPreserveConnections(t *testing.T) {
	if testing.Short() {
		t.Skip("32-seed topology comparison")
	}
	for seed := uint64(1000); seed < 1032; seed++ {
		m, err := Build(seed, TrainingConfig(seed))
		if err != nil {
			t.Fatal(err)
		}
		cfg := m.Config
		cfg.Extra, cfg.RoomsPerNode = 0, 0
		sparse, err := buildAttempt(seed, cfg, m.Attempt)
		if err != nil {
			t.Fatal(seed, err)
		}
		if bytes.Count(m.Tiles, []byte{arena.Floor}) <= bytes.Count(sparse.Tiles, []byte{arena.Floor}) {
			t.Fatal("no extra floor", seed)
		}
		a, b := checkedTopology(t, m), checkedTopology(t, sparse)
		ab, ba := map[int32]int32{}, map[int32]int32{}
		for _, p := range layout().nodes[1:] {
			i, j := a.Labels[p.k], b.Labels[p.k]
			if i == 0 || j == 0 || ab[i] != 0 && ab[i] != j || ba[j] != 0 && ba[j] != i {
				t.Fatalf("topology changed at %v seed %d", arena.At(p.k), seed)
			}
			ab[i], ba[j] = j, i
		}
		for k, id := range a.Labels {
			if (id != 0 && a.Regions[id-1].Exit) != (b.Labels[k] != 0 && b.Regions[b.Labels[k]-1].Exit) {
				t.Fatalf("exit route changed at %v seed %d", arena.At(k), seed)
			}
		}
	}
}

func TestDetectLeak(t *testing.T) {
	m, err := Build(1000, TrainingConfig(1000))
	if err != nil {
		t.Fatal(err)
	}
	r := checkedTopology(t, m)
	for i, p := range layout().nodes[1:] {
		a := r.Labels[p.k]
		if !r.Regions[a-1].Exit {
			continue
		}
		for _, neighbor := range layout().nodes[i+1].adjacent {
			if neighbor == 0 {
				continue
			}
			other := layout().nodes[neighbor].k
			if r.Labels[other] == a {
				continue
			}
			for _, d := range square {
				m.Tiles[(p.k+other)/2+d] = arena.Floor
			}
			if _, err := validation.Check(m); err == nil {
				t.Fatal("unplanned bridge passed validation")
			}
			return
		}
	}
	t.Fatal("no seam found")
}
