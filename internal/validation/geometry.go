package validation

import (
	"fmt"

	"datsescape.local/mapgen/arena"
)

const (
	nw = 1 << iota
	ne
	sw
	se
	full = nw | ne | sw | se
)

func checkGeometry(g arena.Grid, q []int) error {
	// Record which of the four adjacent 2x2 squares are completely open.
	// The fixed perimeter includes single-file spawn exits.
	mask := make([]byte, N)
	// Grid.Check has already ruled out walkable cells on the border.
	for k, tile := range g {
		if !arena.Walkable(tile) ||
			!arena.Walkable(g[k+1]) || !arena.Walkable(g[k+W]) || !arena.Walkable(g[k+W+1]) {
			continue
		}
		mask[k] |= se
		mask[k+1] |= sw
		mask[k+W] |= ne
		mask[k+W+1] |= nw
	}
	for k, bits := range mask {
		if radius[k] >= arena.StartRadius || !arena.Walkable(g[k]) {
			mask[k] = 0
			continue
		}
		// Every possible step must have a second lane on at least one
		// side. Two wide passages meeting at just a corner also fail.
		if bits == nw|se || bits == ne|sw {
			return fmt.Errorf("single-cell junction at %v", arena.At(k))
		}
		for _, d := range [...]int{1, W} {
			pair := byte(ne | se)
			if d == W {
				pair = sw | se
			}
			if bits&pair == 0 && radius[k+d] < arena.StartRadius && arena.Walkable(g[k+d]) {
				return fmt.Errorf("single-file passage from %v to %v", arena.At(k), arena.At(k+d))
			}
		}
		if bits == full && !roomWindow(k) {
			mask[k] = 0
		}
	}

	// A 3x3 open window cannot fit in a two-wide corridor. Its centers
	// form a solid (width-2) x (height-2) rectangle inside a valid room.
	// Check the whole component so a bigger room cannot pass as a subrect.
	for k, bits := range mask {
		if bits != full {
			continue
		}
		q = append(q[:0], k)
		mask[k] = 0
		x0, y0 := k%W, k/W
		x1, y1 := x0, y0
		for i := 0; i < len(q); i++ {
			p := q[i]
			x0, x1 = min(x0, p%W), max(x1, p%W)
			y1 = max(y1, p/W)
			for _, d := range [...]int{-W - 1, -W, -W + 1, -1, 1, W - 1, W, W + 1} {
				if mask[p+d] == full {
					mask[p+d] = 0
					q = append(q, p+d)
				}
			}
		}
		w, h := x1-x0+3, y1-y0+3
		if (w != 4 && w != 6) || (h != 4 && h != 6) || len(q) != (w-2)*(h-2) {
			return fmt.Errorf("invalid room within %dx%d at (%d,%d)", w, h, x0-1, y0-1)
		}
	}
	return nil
}

// The evacuation square, the two circular lanes and the spawn area
// are separate structures. A room window must lie entirely in the maze.
func roomWindow(k int) bool {
	for _, d := range [...]int{-W - 1, -W, -W + 1, -1, 0, 1, W - 1, W, W + 1} {
		r := radius[k+d]
		if arena.Center(k+d) || r >= arena.MiddleRingInner && r < arena.MiddleRingOuter || r >= arena.OuterRingInner {
			return false
		}
	}
	return true
}
