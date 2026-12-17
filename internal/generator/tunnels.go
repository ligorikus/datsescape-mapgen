package generator

import (
	"math/rand/v2"

	"datsescape.local/mapgen/arena"
)

type arm struct {
	winding bool
	root    int // 1-based root ID, zero for the unused arm on three-gate maps
	tip     int
	blocks  []int // 2x2 origins on the winding part by the exit
	lane    []int // lattice nodes from the central arm to the ring
}

// Reserve a single winding path per approach before growing any regions.
// It passes to one side of the axis, then crosses it to the other side.
// The first bend is far enough from E that adjacent arms cannot intersect.
func (f *forest) reserveTunnels(rng *rand.Rand) {
	f.owner[f.centerNode] = -1
	for j := range dirs {
		a := &f.arms[j]
		i := f.centerNode
		walk := func(direction, count int) {
			for step := 0; step < count; step++ {
				next := f.nodes[i].adjacent[direction]
				a.blocks = append(a.blocks, (f.nodes[i].k+f.nodes[next].k)/2, f.nodes[next].k)
				f.owner[next] = -1
				i = next
			}
		}
		// Directions are paired as east/west (0,1) and south/north (2,3).
		side := rng.IntN(2)
		if j < 2 {
			side += 2
		}
		offset := 1 + rng.IntN(2)
		first, middle, last := 3+rng.IntN(6), 2+rng.IntN(3), 1+rng.IntN(2)
		if a.root != 0 {
			// End the two sideways legs on the gate's side of the axis.
			// For an axial gate use a smaller wiggle in both directions.
			p := arena.At(f.roots[a.root-1].cell)
			lateral := p.X - c
			if j < 2 {
				lateral = p.Y - c
			}
			if lateral == 0 {
				offset, last = 1, 1
			} else {
				if (lateral > 0) == (dirs[side] > 0) {
					side ^= 1
				}
				last = min(last, max(lateral, -lateral)/4)
			}
		}
		walk(j, first)
		walk(side, offset)
		walk(j, middle)
		walk(side^1, offset+last)
		walk(j, 1)
		a.tip = f.nodes[i].adjacent[j]
	}
}

// Pin the entire approach before growing adjacent regions. Reserve only
// the through path and its bounded spurs for each winning gate.
func (f *forest) carveTunnels(rng *rand.Rand) bool {
	f.connected = make([]bool, len(f.roots)+1)
	for i := range f.arms {
		a := &f.arms[i]
		if a.root != 0 {
			if !f.reserveRoute(a, i, rng) {
				return false
			}
			f.connected[a.root] = true
			f.through++
			a.blocks = append(a.blocks, f.nodes[a.tip].k-2*dirs[i])
		}
		for _, k := range a.blocks {
			f.carve(k)
		}
	}
	// All main paths have priority over every dead end.
	for _, a := range f.arms {
		if a.root != 0 {
			f.deadEnds(a, rng)
		}
	}
	return true
}

// On some maps allow a single shallow, two-wide recess. Its four other
// neighbours must be walls, so it can never lead to a second passage.
func (f *forest) carvePocket(rng *rand.Rand) {
	if rng.IntN(2) == 0 {
		return
	}
	a := f.arms[rng.IntN(len(f.arms))]
	for _, i := range rng.Perm(len(a.blocks) - 8) {
		i += 6
		k := a.blocks[i]
		d := (k - a.blocks[i-1]) / 2
		if a.blocks[i+1]-k != 2*d {
			continue
		}
		side, across := w, 1
		if d == w || d == -w {
			side, across = 1, w
		}
		if rng.IntN(2) == 0 {
			side = -side
		}
		b := k + side
		if side > 0 {
			b += side
		}
		if f.grid[b] == arena.Wall && f.grid[b+across] == arena.Wall &&
			f.grid[b+side] == arena.Wall && f.grid[b+side+across] == arena.Wall &&
			f.grid[b-across] == arena.Wall && f.grid[b+2*across] == arena.Wall {
			f.grid[b], f.grid[b+across] = arena.Floor, arena.Floor
			return
		}
	}
}
