package generator

import (
	"math/rand/v2"

	"datsescape.local/mapgen/arena"
)

// Rooms are conservative near cuts. A four-cell side extends the node by one
// cell. A six-cell side covers the next node, so require a common owner.
func (f *forest) placeRooms(cfg arena.Config, rng *rand.Rand) {
	used := make([]bool, n)
	// Reserve the lane and two tiles on each side. The optional 2x1
	// recess needs a wall behind it even after adding rooms.
	for _, arm := range f.arms {
		for _, k := range arm.blocks {
			for y := -2; y <= 3; y++ {
				for x := -2; x <= 3; x++ {
					used[k+y*w+x] = true
				}
			}
		}
	}
	for count := int(float64(len(f.nodes)-1)*cfg.RoomsPerNode + .5); count > 0; count-- {
		width, height := 4, 4
		if rng.Float64() < .34 {
			width = 6
		}
		if rng.Float64() < .34 {
			height = 6
		}
		for trial := 0; trial < 150; trial++ {
			i := 1 + rng.IntN(len(f.nodes)-1)
			p := f.nodes[i]
			if f.owner[i] < 0 || f.connected[f.owner[i]] || p.r < 9 || p.r > 382 || p.r > 188 && p.r < 209 {
				continue
			}
			// Reallocate some rooms to decoy regions to avoid short-circuiting
			// the hard crossings.
			if cfg.OuterDifficulty == arena.Hard && p.r > 200 && f.outgoing[f.owner[i]] > 0 && rng.IntN(2) == 0 {
				continue
			}
			right, down := p.adjacent[0], p.adjacent[2]
			if width == 6 && f.owner[right] != f.owner[i] || height == 6 && f.owner[down] != f.owner[i] ||
				width == 6 && height == 6 && f.owner[f.nodes[right].adjacent[2]] != f.owner[i] {
				continue
			}
			k := p.k
			if width == 4 {
				k--
			}
			if height == 4 {
				k -= w
			}
			if !f.fitsRoom(k, width, height, used) {
				continue
			}
			for y := -4; y < height+4; y++ {
				for x := -4; x < width+4; x++ {
					used[k+y*w+x] = true
				}
			}
			for y := 0; y < height; y++ {
				for x := 0; x < width; x++ {
					f.grid[k+y*w+x] = arena.Floor
				}
			}
			break
		}
	}
}

func (f *forest) fitsRoom(k, width, height int, used []bool) bool {
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if used[k+y*w+x] {
				return false
			}
		}
	}
	for _, i := range []int{k, k + width - 1, k + (height-1)*w, k + (height-1)*w + width - 1} {
		r := radial(i, 0)
		if r < 6 || r > 384 || r > 190 && r < 207 {
			return false
		}
	}
	return true
}
