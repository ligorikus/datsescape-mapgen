package generator

import (
	_ "embed"
	"encoding/json"
	"slices"

	"datsescape.local/mapgen/arena"
)

// Rows of [first tile, length] for the walkable parts of the fixed perimeter.
//
//go:embed perimeter.json
var perimeter []byte

// A connected area is active if it contains exactly one 3x3 pad.
func buildSpawns(g arena.Grid) ([]arena.Spawn, []arena.Point) {
	var spans [][2]int
	if err := json.Unmarshal(perimeter, &spans); err != nil {
		panic(err)
	}
	for _, s := range spans {
		for i := s[0]; i < s[0]+s[1]; i++ {
			g[i] = arena.Floor
		}
	}
	var spawns []arena.Spawn
	var inactive []arena.Point
	seen := make([]bool, n)
	eligible := func(k int) bool { return g[k] == arena.Floor && radial(k, 0) >= 396.5 }
	for i := range g {
		if seen[i] || !eligible(i) {
			continue
		}
		seen[i] = true
		q := []int{i}
		var area, slots []arena.Point
		for a := 0; a < len(q); a++ {
			k := q[a]
			area = append(area, arena.At(k))
			for _, d := range dirs {
				j := k + d
				if !seen[j] && eligible(j) {
					seen[j] = true
					q = append(q, j)
				}
			}
			full := true
			for _, d := range []int{-w - 1, -w, 1 - w, -1, 1, w - 1, w, w + 1} {
				if !eligible(k + d) {
					full = false
					break
				}
			}
			if full {
				for y := -1; y <= 1; y++ {
					for x := -1; x <= 1; x++ {
						slots = append(slots, arena.At(k+y*w+x))
					}
				}
			}
		}
		if len(slots) == 9 {
			spawns = append(spawns, arena.Spawn{Area: area, Slots: slots})
		} else {
			inactive = append(inactive, area...)
		}
	}
	return spawns, inactive
}

// Independent snapshots for the engine. A caller may change any returned slice.
func cloneSpawns(original []arena.Spawn) []arena.Spawn {
	out := make([]arena.Spawn, len(original))
	for i, s := range original {
		out[i] = arena.Spawn{Area: slices.Clone(s.Area), Slots: slices.Clone(s.Slots)}
	}
	return out
}
