package validation

import (
	"fmt"

	"datsescape.local/mapgen/arena"
)

// Check all starting areas and reachability under the no-reentry rule.
func access(m arena.Map, q []int) error {
	if len(m.Spawns) == 0 {
		return fmt.Errorf("no starting pads")
	}
	zones := make([]int16, N)
	mark := func(p arena.Point, id int16) error {
		if !p.Inside() || m.Tiles[p.Index()] != arena.Floor || radius[p.Index()] < 396.5 || zones[p.Index()] != 0 {
			return fmt.Errorf("invalid start cell %v", p)
		}
		zones[p.Index()] = id
		return nil
	}
	for _, p := range m.Inactive {
		if err := mark(p, -1); err != nil {
			return err
		}
	}
	for j, s := range m.Spawns {
		if j >= 32766 || len(s.Area) == 0 || len(s.Slots) < 7 {
			return fmt.Errorf("invalid pad %d", j)
		}
		for _, p := range s.Area {
			if err := mark(p, int16(j+1)); err != nil {
				return err
			}
		}
		seen := make(map[arena.Point]bool)
		for _, p := range s.Slots {
			if !p.Inside() || zones[p.Index()] != int16(j+1) || seen[p] {
				return fmt.Errorf("invalid slot %v on pad %d", p, j)
			}
			seen[p] = true
		}
	}
	for i, v := range m.Tiles {
		r := radius[i]
		if (r >= 197 && r < 200 || r >= 392 && r < 394) && v != arena.Floor {
			return fmt.Errorf("ring interrupted at %v", arena.At(i))
		}
		if r >= 396.5 && v == arena.Floor && zones[i] == 0 {
			return fmt.Errorf("unmarked start at %v", arena.At(i))
		}
	}
	// Reverse BFS: outside -> own pad is the reverse of leaving it. Once in
	// a pad, the reverse traversal cannot leave or switch to another pad.
	// Inactive floor must be connected too. Let the search enter it, but
	// never leave it, so it cannot make a blocked route appear reachable.
	seen := make([]bool, N)
	q = append(q, C*W+C)
	seen[q[0]] = true
	for a := 0; a < len(q); a++ {
		k := q[a]
		for _, d := range steps {
			j := k + d
			if seen[j] || !arena.Walkable(m.Tiles[j]) {
				continue
			}
			if zones[j] >= 0 && zones[k] != 0 && zones[j] != zones[k] {
				continue
			}
			seen[j] = true
			q = append(q, j)
		}
	}
	for i, v := range m.Tiles {
		if arena.Walkable(v) && !seen[i] {
			return fmt.Errorf("no permitted path from %v", arena.At(i))
		}
	}
	return nil
}
