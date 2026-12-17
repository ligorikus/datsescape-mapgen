package validation

import (
	"fmt"

	"datsescape.local/mapgen/arena"
)

type tunnel struct {
	protected, joined                     bool
	pockets                               int
	direct                                bool
	deadEnds, longEnds, forks             int
	sideRuns, longestSideRun, sideChanges int
}

func checkTunnels(g arena.Grid, cfg arena.Config) error {
	pockets, joined := 0, 0
	for j, name := range [...]string{"east", "west", "south", "north"} {
		t := inspectTunnel(g, steps[j])
		if !t.protected {
			return fmt.Errorf("short, branched or incomplete %s tunnel", name)
		}
		pockets += t.pockets
		if t.joined {
			if err := t.checkApproach(cfg.Difficulty); err != nil {
				return fmt.Errorf("%s approach: %w", name, err)
			}
			joined++
		}
	}
	if pockets > 1 || joined != cfg.InnerThrough {
		return fmt.Errorf("unexpected central pockets or connections: %d, %d", pockets, joined)
	}
	return nil
}

func (t tunnel) checkApproach(difficulty string) error {
	if !t.direct {
		return fmt.Errorf("broken wall, unbounded branch or longitudinal reversal")
	}
	maxLong, maxForks := 3, 2
	switch difficulty {
	case arena.Easy:
		maxLong, maxForks = 1, 0
	case arena.Normal:
		maxLong, maxForks = 2, 1
	}
	if t.deadEnds < 6 || t.deadEnds > 13 || t.longEnds > maxLong || t.forks > maxForks {
		return fmt.Errorf("unexpected side passages: %d total, %d long, %d forked", t.deadEnds, t.longEnds, t.forks)
	}
	if t.sideChanges < 2 || t.sideChanges > 4 || t.sideRuns < 8 || t.longestSideRun > 24 {
		return fmt.Errorf("abrupt or missing bends")
	}
	return nil
}

func openBlock(g arena.Grid, k int) bool {
	return arena.Walkable(g[k]) && arena.Walkable(g[k+1]) &&
		arena.Walkable(g[k+W]) && arena.Walkable(g[k+W+1])
}

func inspectTunnel(g arena.Grid, axis int) tunnel {
	side := W
	if axis == W || axis == -W {
		side = 1
	}
	// The first eight tiles outside the exit must have two closed walls.
	for offset := 3; offset < 11; offset++ {
		k := C*W + C + offset*axis
		if !arena.Walkable(g[k]) || !arena.Walkable(g[k+side]) ||
			g[k-side] != arena.Wall || g[k+2*side] != arena.Wall {
			return tunnel{}
		}
	}
	var t tunnel
	traceTunnel(g, axis, &t)
	return t
}

// Follow two-wide floor without any generator labels. One incoming and one
// outgoing direction is a turn, not a fork. Both sideways legs must occur,
// and the second must carry the path to the other side of the original axis.
func traceTunnel(g arena.Grid, axis int, t *tunnel) {
	k, d := C*W+C, axis
	path := []int{k}
	var runs [5]int
	bends, lateral := 0, 0
	for bends < 4 || runs[4] < 2 {
		// Bounds on travel also keep all flat indexing inside the central area.
		if len(path) > 40 {
			return
		}
		next := axis
		// The first two blocks are known straight from the wall check. West and
		// north start with a block fully inside the 5x5 evacuation square.
		if len(path) > 2 {
			next = 0
			for _, candidate := range steps {
				if candidate == -d || !openBlock(g, k+2*candidate) {
					continue
				}
				if next != 0 {
					return
				}
				next = candidate
			}
			if next == 0 {
				return
			}
		}
		if next != d {
			if runs[bends]%2 != 0 || bends == 4 {
				return
			}
			bends++
			switch bends {
			case 1:
				lateral = next
			case 2, 4:
				if next != axis {
					return
				}
			case 3:
				if next != -lateral {
					return
				}
			}
		}
		d = next
		k += 2 * d
		path = append(path, k)
		runs[bends]++
	}
	if runs[0] < 6 || runs[2] < 4 || runs[3] <= runs[1] {
		return
	}
	joined := openBlock(g, k+2*axis)
	if joined {
		if !openBlock(g, k+4*axis) {
			return
		}
		path = append(path, k+2*axis)
	}

	// Check every single tile along both walls, including the corners.
	// An allowed recess is exactly two cells wide and one cell deep.
	var pockets int
	for i := 1; i < len(path); i++ {
		k := path[i]
		for _, side := range steps {
			n := k + 2*side
			if n == path[i-1] || i+1 < len(path) && n == path[i+1] ||
				joined && i == len(path)-1 && side == axis {
				continue
			}
			b, along := outsideFace(k, side)
			if (g[b] == arena.Wall || g[b] == arena.Exit) &&
				(g[b+along] == arena.Wall || g[b+along] == arena.Exit) {
				continue
			}
			if i+1 == len(path) || path[i-1]+path[i+1] != 2*k ||
				g[b] != arena.Floor || g[b+along] != arena.Floor ||
				g[b+side] != arena.Wall || g[b+side+along] != arena.Wall ||
				g[b-along] != arena.Wall || g[b+2*along] != arena.Wall {
				return
			}
			pockets++
		}
	}
	t.protected, t.pockets, t.joined = true, pockets, joined
	if joined {
		t.direct = t.directToRing(g, path[len(path)-1], axis)
	}
}

// The two cells immediately outside one face of a 2x2 block are b and
// b+along. The block origin is always its north-west cell.
func outsideFace(k, side int) (b, along int) {
	b, along = k+side, W
	if side > 0 {
		b += side
	}
	if side == W || side == -W {
		along = 1
	}
	return b, along
}

// Check both tiles of each face. A partial opening, even one missing
// wall tile, is never a valid side path. Exclude the incoming edge.
func continuations(g arena.Grid, k, d int) (a, b int, ok bool) {
	for _, side := range steps {
		if side == -d {
			continue
		}
		i, along := outsideFace(k, side)
		if g[i] == arena.Wall && g[i+along] == arena.Wall {
			continue
		}
		if b != 0 || !openBlock(g, k+2*side) {
			return 0, 0, false
		}
		b, a = a, side
	}
	return a, b, true
}

// Follow a side passage to its sealed tip. A single split may have two
// closed tails, the shorter at most eight cells. Zero depth means the
// passage is not an allowed dead end (including loops and live exits).
func sideTree(g arena.Grid, k, d, limit int, allowSplit bool) (depth, tail int) {
	for length := 2; length <= limit; length += 2 {
		k += 2 * d
		if zone[k] != 1 || !openBlock(g, k) {
			return 0, 0
		}
		next, other, ok := continuations(g, k, d)
		if !ok || length%4 != 0 && (next != d || other != 0) {
			return 0, 0
		}
		if next == 0 {
			return length, 0
		}
		if other != 0 {
			if !allowSplit {
				return 0, 0
			}
			a, _ := sideTree(g, k, next, limit-length, false)
			b, _ := sideTree(g, k, other, limit-length, false)
			if min(a, b) == 0 || min(a, b) > 8 {
				return 0, 0
			}
			return length + max(a, b), min(a, b)
		}
		d = next
	}
	return 0, 0
}

func (t *tunnel) directToRing(g arena.Grid, k, axis int) bool {
	d, lastSide, run := axis, 0, 0
	for {
		k += 2 * d
		if !openBlock(g, k) {
			return false
		}
		if zone[k] != 1 || zone[k+1] != 1 || zone[k+W] != 1 || zone[k+W+1] != 1 {
			return straightGate(g, k, d)
		}
		next, other, ok := continuations(g, k, d)
		if !ok || next == 0 {
			return false
		}
		if other != 0 {
			a, at := sideTree(g, k, next, 24, true)
			b, bt := sideTree(g, k, other, 24, true)
			if (a == 0) == (b == 0) {
				return false
			}
			if a > 0 {
				next = other
			}
			t.deadEnds++
			if a+b > 12 {
				t.longEnds++
			}
			if at+bt > 0 {
				t.forks++
			}
		}
		if next == -axis {
			return false
		}
		if next != axis {
			if d == axis {
				t.sideRuns++
				run = 0
			}
			run += 2
			t.longestSideRun = max(t.longestSideRun, run)
			if lastSide != 0 && lastSide != next {
				t.sideChanges++
			}
			lastSide = next
		}
		d = next
	}
}

// The circular boundary can intersect the two lanes at different depths.
// Check the remaining strip one cell at a time until both enter the ring.
func straightGate(g arena.Grid, k, d int) bool {
	side := W
	if d == W || d == -W {
		side = 1
	}
	if d < 0 {
		k -= d
	}
	const ring = arena.MiddleRingInner
	for ; radius[k] < ring || radius[k+side] < ring; k += d {
		if g[k] != arena.Floor || g[k+side] != arena.Floor ||
			radius[k-side] < ring && g[k-side] != arena.Wall ||
			radius[k+2*side] < ring && g[k+2*side] != arena.Wall {
			return false
		}
	}
	return true
}
