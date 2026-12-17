package mapgen_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"datsescape.local/mapgen"
	"datsescape.local/mapgen/arena"
	"datsescape.local/mapgen/internal/validation"
)

func ExampleGenerate() {
	const seed = 42
	m, err := mapgen.Generate(seed, mapgen.TrainingConfig(seed))
	if err != nil {
		panic(err)
	}
	fmt.Println(len(m.Tiles), len(m.Spawns), len(m.Spawns[0].Slots))
	// Output: 677329 251 9
}

func TestSeededMap(t *testing.T) {
	for _, tt := range []struct {
		seed    uint64
		through int
		hash    string
	}{
		{42, 4, "614bd46d324e33633ec84bbb9ba3a6abc94f7836999aff5892782666e3886f8d"},
		{1001, 3, "501cf5fbfadcfa161437b34852d3714ce79b35a230e816716628e5e3cf79e77c"},
	} {
		m, err := mapgen.Generate(tt.seed, mapgen.TrainingConfig(tt.seed))
		if err != nil {
			t.Fatal(err)
		}
		if m.Config.InnerThrough != tt.through || fmt.Sprintf("%x", sha256.Sum256(m.Tiles)) != tt.hash {
			t.Fatalf("unexpected layout for seed %d", tt.seed)
		}
		if len(m.Spawns) != 251 || len(m.Inactive) != 1246 {
			t.Fatalf("unexpected starting areas: %d pads, %d blocked tiles", len(m.Spawns), len(m.Inactive))
		}
		for _, pad := range m.Spawns {
			if len(pad.Slots) != 9 {
				t.Fatal("expected 3x3 pad")
			}
		}
		data, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		m.Spawns[0].Area[0] = arena.Point{}
		m.Spawns[0].Slots[0] = arena.Point{}
		m.Inactive[0] = arena.Point{}
		m.Tiles[0] = arena.Floor
		again, err := mapgen.Generate(tt.seed, m.Config)
		if err != nil {
			t.Fatal(err)
		}
		var original arena.Map
		if err = json.Unmarshal(data, &original); err != nil || !reflect.DeepEqual(original, again) {
			t.Fatal("shared state or nondeterministic replay", err)
		}
	}
}

func TestRejectInvalidGeometry(t *testing.T) {
	m, err := mapgen.Generate(42, mapgen.TrainingConfig(42))
	if err != nil {
		t.Fatal(err)
	}
	for _, size := range [][2]int{{8, 6}, {1, 7}} {
		bad := m
		bad.Tiles = slices.Clone(m.Tiles)
		// Isolate the fixture from existing rooms and passages.
		for y := 0; y < 12; y++ {
			for x := 0; x < 12; x++ {
				k := (arena.C+y)*arena.W + arena.C + 65 + x
				bad.Tiles[k] = arena.Wall
				if x >= 1 && x <= size[0] && y >= 1 && y <= size[1] {
					bad.Tiles[k] = arena.Floor
				}
			}
		}
		if _, err := validation.Check(bad); err == nil || !strings.Contains(err.Error(), "invalid maze geometry") {
			t.Fatalf("expected a geometry error for %v, got %v", size, err)
		}
	}
}

func TestRejectInvalid(t *testing.T) {
	for _, f := range []func(*mapgen.Config){
		func(c *mapgen.Config) { c.InnerThrough = 2 },
		func(c *mapgen.Config) { c.InnerThrough = 5 },
		func(c *mapgen.Config) { c.OuterDeep = 0 },
		func(c *mapgen.Config) { c.Difficulty = "invalid" },
		func(c *mapgen.Config) { c.OuterDifficulty = "invalid" },
		func(c *mapgen.Config) { c.GatePattern = "invalid" },
		func(c *mapgen.Config) { c.Newest = -1 },
		func(c *mapgen.Config) { c.Attempts = 0 },
	} {
		c := mapgen.DefaultConfig()
		f(&c)
		if _, err := mapgen.Generate(0, c); err == nil {
			t.Fatal("accepted invalid config", c)
		}
	}
	cfg := mapgen.DefaultConfig()
	cfg.InnerRegions = 5
	cfg.InnerThrough = 4
	cfg.Attempts = 2
	if _, err := mapgen.Generate(1, cfg); err == nil || !strings.Contains(err.Error(), "after 2 attempts") {
		t.Fatal("missing retry limit", err)
	}
}

func TestSpawnsFailClosed(t *testing.T) {
	for _, change := range []func(*arena.Map){
		func(m *arena.Map) { m.Spawns[0].Slots[0] = m.Spawns[1].Slots[0] },
		func(m *arena.Map) { m.Spawns[0].Slots[0] = m.Spawns[0].Slots[1] },
		func(m *arena.Map) { m.Inactive = nil },
		func(m *arena.Map) {
			// Even a blocked tile must be physically connected to the perimeter.
			p := arena.Point{X: 1, Y: 1}
			m.Tiles[p.Index()] = arena.Floor
			m.Inactive = append(m.Inactive, p)
		},
		func(m *arena.Map) { m.Config.InnerThrough = 7 - m.Config.InnerThrough },
		func(m *arena.Map) { m.Tiles[m.Spawns[0].Slots[0].Index()] = arena.Wall },
		func(m *arena.Map) {
			// Block the neck of a pad with a second restricted zone. It still
			// has a geometric route through floor, but the move would be illegal.
			for i, s := range m.Spawns {
				if len(s.Area) <= len(s.Slots) {
					continue
				}
				m.Spawns[i].Area = slices.Clone(s.Slots)
				for _, p := range s.Area {
					if !slices.Contains(s.Slots, p) {
						m.Inactive = append(m.Inactive, p)
					}
				}
				return
			}
		},
	} {
		m, err := mapgen.Generate(10, mapgen.TrainingConfig(10))
		if err != nil {
			t.Fatal(err)
		}
		change(&m)
		if _, err = validation.Check(m); err == nil {
			t.Error("accepted a corrupted map")
		}
	}
}

func TestResolveDifficulty(t *testing.T) {
	cfg := mapgen.TrainingConfig(1001)
	m, err := mapgen.Generate(1001, cfg)
	if err != nil || m.Config.GateJitter() == 0 {
		t.Fatal("missing resolved difficulty", m.Config, err)
	}
	replay, err := mapgen.Generate(m.Seed, m.Config)
	if err != nil || !reflect.DeepEqual(replay, m) {
		t.Fatal("cannot replay mixed map with stored difficulty", err)
	}
	for _, field := range []*string{&m.Config.Difficulty, &m.Config.OuterDifficulty, &m.Config.GatePattern} {
		saved := *field
		*field = ""
		if _, err := validation.Check(m); err == nil {
			t.Fatal("accepted unresolved profile in saved map", saved)
		}
		*field = saved
	}
}

// Compare the exit component only. Room placement can change in decoy regions.
func TestOuterDifficultyPreservesExitRoutes(t *testing.T) {
	const seed = 12093
	cfg := mapgen.TrainingConfig(seed)
	cfg.Difficulty = arena.Normal
	cfg.OuterDifficulty = arena.Easy
	easy, err := mapgen.Generate(seed, cfg)
	if err != nil {
		t.Fatal(err)
	}
	cfg.OuterDifficulty = arena.Hard
	hard, err := mapgen.Generate(seed, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if slices.Equal(easy.Tiles, hard.Tiles) {
		t.Fatal("outer difficulty had no effect")
	}
	exitRegion := func(m arena.Map) []int32 {
		topo, err := validation.Check(m)
		if err != nil {
			t.Fatal(err)
		}
		return topo.Labels
	}
	a, b := exitRegion(easy), exitRegion(hard)
	center := arena.C*arena.W + arena.C
	for k := range easy.Tiles {
		if (a[k] == a[center]) != (b[k] == b[center]) {
			t.Fatalf("exit route changed at %v", arena.At(k))
		}
	}
}
