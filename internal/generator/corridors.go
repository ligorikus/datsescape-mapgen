package generator

import (
	"math"
	"math/rand/v2"

	"datsescape.local/mapgen/arena"
)

func (f *forest) carve(k int) {
	for _, d := range square {
		if f.grid[k+d] != arena.Exit {
			f.grid[k+d] = arena.Floor
		}
	}
}

// Grow a spanning tree from the active nodes of a single region.
func (f *forest) growTree(active []int, seen []bool, newest float64, tangential bool, rng *rand.Rand, visit func(int, int)) {
	for len(active) > 0 {
		j := len(active) - 1
		if rng.Float64() >= newest {
			j = rng.IntN(len(active))
		}
		i := active[j]
		var options [4]int
		m := 0
		for _, k := range f.nodes[i].adjacent {
			if !seen[k] && f.owner[i] == f.owner[k] {
				options[m] = k
				m++
			}
		}
		if m == 0 {
			active[j] = active[len(active)-1]
			active = active[:len(active)-1]
			continue
		}
		k := options[rng.IntN(m)]
		// On hard maps prefer tangential steps. A radial crossing
		// then needs longer sweeps along the annulus.
		if tangential && m > 1 && rng.IntN(2) == 0 {
			p := f.nodes[i]
			for _, candidate := range options[:m] {
				if math.Abs(f.nodes[candidate].r-p.r) < math.Abs(f.nodes[k].r-p.r) {
					k = candidate
				}
			}
		}
		visit(i, k)
		seen[k] = true
		active = append(active, k)
	}
}

func (f *forest) carveCorridors(cfg arena.Config, rng *rand.Rand) {
	seen := make([]bool, len(f.nodes))
	planned := make([]bool, len(f.nodes))
	parent := make([]int, len(f.nodes))
	depth := make([]int, len(f.nodes))
	// Longer crossings leave fewer branch points. Spread out the
	// remaining growth to keep local junction frequencies comparable.
	crossing, fill := cfg.Newest, cfg.Newest
	switch cfg.OuterDifficulty {
	case arena.Easy:
		crossing *= .95
		fill *= .94
	case arena.Normal:
		crossing += (1 - crossing) * .66
		fill *= .89
	case arena.Hard:
		crossing += (1 - crossing) * .90
		fill *= .80
	}
	var active []int
	carve := func(i, k int) {
		f.carve((f.nodes[i].k + f.nodes[k].k) / 2)
		f.carve(f.nodes[k].k)
		depth[k] = depth[i] + 1
	}
	for j, root := range f.roots {
		// The central corridors and side trees were already carved.
		if f.connected[j+1] {
			continue
		}
		seen[root.node] = true
		f.carve(root.cell)
		active = append(active[:0], root.node)
		if destinations := f.destinations[j+1]; len(destinations) > 0 {
			// Only keep the paths to the middle ring from this first tree.
			// Grow the rest with the same rules as ordinary decoy regions.
			planned[root.node] = true
			f.growTree([]int{root.node}, planned, crossing, cfg.OuterDifficulty == arena.Hard, rng, func(i, k int) {
				parent[k] = i
				depth[k] = depth[i] + 1
			})
			for _, end := range destinations {
				for k := end; !seen[k]; k = parent[k] {
					carve(parent[k], k)
					seen[k] = true
					active = append(active, k)
				}
			}
			rng.Shuffle(len(active), func(i, j int) { active[i], active[j] = active[j], active[i] })
		}
		newest := cfg.Newest
		if f.nodes[root.node].r > 200 {
			newest = fill
		}
		f.growTree(active, seen, newest, false, rng, carve)
	}
	// Prefer local loops. A random connection between very distant levels
	// of the spanning tree can bypass a large fraction of a radial corridor.
	var local []int
	var closed int
	for j, p := range f.nodes[1:] {
		i := j + 1
		if f.owner[i] < 0 || f.connected[f.owner[i]] {
			continue
		}
		for _, other := range p.adjacent {
			if other >= i || f.owner[other] != f.owner[i] {
				continue
			}
			k := (p.k + f.nodes[other].k) / 2
			if f.grid[k] != arena.Wall {
				continue
			}
			closed++
			if d := depth[i] - depth[other]; d >= -3 && d <= 3 {
				local = append(local, k)
			}
		}
	}
	rng.Shuffle(len(local), func(i, j int) { local[i], local[j] = local[j], local[i] })
	for _, k := range local[:min(len(local), int(cfg.Extra*float64(closed)))] {
		f.carve(k)
	}
}
