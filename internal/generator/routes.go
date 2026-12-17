package generator

import (
	"math"
	"math/rand/v2"

	"datsescape.local/mapgen/arena"
)

// The path advances along one axis. Each offset is a signed number of
// four-cell sideways steps after advancing one lattice column.
func (f *forest) reserveRoute(a *arm, axis int, rng *rand.Rand) bool {
	goal := f.roots[a.root-1].node
	from, to := arena.At(f.nodes[a.tip].k), arena.At(f.nodes[goal].k)
	forward, across := (to.X-from.X)/4, (to.Y-from.Y)/4
	side := 2
	if axis >= 2 {
		forward, across = across, forward
		side = 0
	}
	if forward < 0 {
		forward = -forward
	}
	if across < 0 {
		across = -across
		side++
	}

	// Each step away from the destination and back costs eight tiles.
	// Axial gates need more lateral travel than diagonal ones.
	direct := max(to.X-c, c-to.X) + max(to.Y-c, c-to.Y)
	target := 280 + rng.IntN(24)
	minReturn := 6
	if direct >= 248 && f.difficulty != arena.Easy {
		// Diagonal gates can also have a substantial detour.
		minReturn += rng.IntN(4)
	}
	budget := min(11, max(minReturn, (target-direct-3)/8))
	if a.winding {
		budget = min(11, max(budget, (25-across)/2))
	}
	shifts := lateralRuns(across, forward, budget, a.winding, rng)
	i := a.tip
	move := func(dir int) bool {
		if i == 0 || f.owner[i] != 0 {
			return false
		}
		next := f.nodes[i].adjacent[dir]
		if next == 0 {
			return false
		}
		f.owner[i] = a.root
		a.lane = append(a.lane, i)
		f.carve(f.nodes[i].k)
		f.carve((f.nodes[i].k + f.nodes[next].k) / 2)
		i = next
		return true
	}
	for _, shift := range shifts {
		if !move(axis) {
			return false
		}
		dir := side
		if shift < 0 {
			dir ^= 1
			shift = -shift
		}
		for j := 0; j < shift; j++ {
			if !move(dir) {
				return false
			}
		}
	}
	return i == goal
}

// Split the lateral travel into broad sweeps. The cubic interpolation
// eases into each change of direction. Rounding cumulative positions
// preserves both the endpoint and the distance even on a coarse grid.
func lateralRuns(across, forward, budget int, winding bool, rng *rand.Rand) []int {
	returns := 2
	if across < forward && rng.IntN(4) == 0 {
		returns = 1
	}
	spans := make([]int, 2*returns+1)
	if forward < 2*len(spans) {
		return nil
	}
	for i := range spans {
		spans[i] = 1
	}
	for i := returns + 1; i < across+budget; i++ {
		spans[2*rng.IntN(returns+1)]++
	}
	for i := returns; i < budget; i++ {
		spans[2*rng.IntN(returns)+1]++
	}

	// A wide sweep gets more samples. Vary their spacing along the main
	// axis and leave a straight stretch around each reversal.
	samples := min(forward-len(spans), 9+across/6+rng.IntN(5))
	if winding {
		// Each nonzero shift contributes two turns. Leave at least one
		// straight column at reversals even on short diagonal approaches.
		samples = min(forward-len(spans), across+2*budget, 23+rng.IntN(3))
	}
	counts := make([]int, len(spans))
	for i := range counts {
		counts[i] = 1
	}
	for n := len(spans); n < samples; n++ {
		best := 0
		for i := range spans {
			if spans[i]*counts[best] > spans[best]*counts[i] {
				best = i
			}
		}
		counts[best]++
	}
	gaps := make([]int, samples+1)
	for n := samples + len(spans); n < forward; n++ {
		gaps[rng.IntN(len(gaps))]++
	}
	shifts := make([]int, forward)
	col, sample := 0, 0
	for i, span := range spans {
		if i%2 == 1 {
			span = -span
		}
		prev := 0
		for j := 1; j <= counts[i]; j++ {
			t := float64(j) / float64(counts[i])
			// Blend smoothstep with linear travel to limit the steepest
			// jump on diagonal approaches.
			eased := 0.4*t + 0.6*t*t*(3-2*t)
			x := int(math.Round(float64(span) * eased))
			col += gaps[sample]
			shifts[col] = x - prev
			prev = x
			sample++
			col++
		}
		col++
	}
	return shifts
}

// Most distractions are short. A few have a longer stem or a single
// secondary fork. Reserve all of them before decoys spread into the maze.
func (f *forest) deadEnds(a arm, rng *rand.Rand) {
	want, long, forks := 8+rng.IntN(5), 1+rng.IntN(2), 1
	switch f.difficulty {
	case arena.Easy:
		want, long, forks = 7+rng.IntN(4), rng.IntN(2), 0
	case arena.Hard:
		want, long, forks = 10+rng.IntN(4), 2+rng.IntN(2), 2
	}
	used := make([]bool, len(a.lane))
	for _, at := range rng.Perm(len(a.lane)) {
		if at < 2 || at+3 >= len(a.lane) || used[at] {
			continue
		}
		length := 1
		if long > 0 && rng.IntN(want) < long {
			length = 4 + rng.IntN(3)
		} else if rng.IntN(2) == 0 {
			length++
			if rng.IntN(4) == 0 {
				length++
			}
		}
		stem := f.spur(a.lane[at], a.root, length, rng)
		if len(stem) == 0 {
			continue
		}
		if len(stem) > 3 {
			long--
		}
		// Split once, away from the main corridor. The shorter tail
		// cannot reach farther than the original tip.
		if forks > 0 && len(stem) >= 2 && rng.IntN(2) == 0 {
			split := rng.IntN(len(stem) - 1)
			depth := min(1+rng.IntN(2), len(stem)-split-1)
			if len(f.spur(stem[split], a.root, depth, rng)) > 0 {
				forks--
			}
		}
		for j := at - 2; j <= at+2; j++ {
			used[j] = true
		}
		want--
		if want == 0 {
			break
		}
	}
}

func (f *forest) spur(i, root, length int, rng *rand.Rand) []int {
	path := make([]int, 0, length)
	for j := 0; j < length; j++ {
		var choices [4]int
		count := 0
		for _, k := range f.nodes[i].adjacent {
			if k != 0 && f.owner[k] == 0 && f.nodes[k].r < 186 && f.canSpare(k) {
				choices[count] = k
				count++
			}
		}
		if count == 0 {
			break
		}
		next := choices[rng.IntN(count)]
		f.owner[next] = root
		f.carve((f.nodes[i].k + f.nodes[next].k) / 2)
		f.carve(f.nodes[next].k)
		path = append(path, next)
		i = next
	}
	return path
}

// Don't cut off a pocket of unclaimed nodes from the surrounding maze.
// Count runs of free neighbours around k, joining perpendicular neighbours
// only if the diagonal between them is free too. One side is always taken
// by the stem of the dead end.
func (f *forest) canSpare(k int) bool {
	around := [...]int{0, 2, 1, 3}
	free := func(i int) bool { return i != 0 && f.owner[i] == 0 }
	groups := 0
	for i, d := range around {
		a := f.nodes[k].adjacent[d]
		if !free(a) {
			continue
		}
		groups++
		next := around[(i+1)%4]
		if free(f.nodes[k].adjacent[next]) && free(f.nodes[a].adjacent[next]) {
			groups--
		}
	}
	return groups <= 1
}
