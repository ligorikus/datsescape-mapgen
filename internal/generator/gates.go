package generator

import (
	"math"
	"math/rand/v2"

	"datsescape.local/mapgen/arena"
)

type placed struct {
	border *border
	points []opening
}

// Exclude adjacent cuts that would merge when projected into a two-cell strip.
func (p *placed) add(o opening) bool {
	for _, other := range p.points {
		diff := math.Abs(other.angle - o.angle)
		if min(diff, 2*math.Pi-diff)*p.border.radius < 8 {
			return false
		}
	}
	p.points = append(p.points, o)
	return true
}

func (f *forest) connect(b *border, o opening) {
	// Short recesses start on a single boundary pixel. Put the second
	// lane on the ring side, away from the adjacent maze regions.
	side := 0
	if o.node == 0 {
		side = 1
		if o.step == 1 || o.step == -1 {
			side = w
		}
		if math.Abs(radial(o.cell-side, 0)-b.radius) < math.Abs(radial(o.cell+side, 0)-b.radius) {
			side = -side
		}
	}
	for k := o.cell; ; k += o.step {
		depth := b.radius - radial(k, 0)
		if b.towardCenter {
			depth = -depth
		}
		if depth < -2.7 {
			break
		}
		if o.node == 0 {
			f.grid[k], f.grid[k+side] = arena.Floor, arena.Floor
		} else {
			f.carve(k)
		}
	}
}

// Outside the exit cross, regions connect via rings. Choose exits on the
// inner edge of the outer forest before assigning its additional entrances.
func (f *forest) placeGates(cfg arena.Config, rng *rand.Rand) bool {
	inner := placed{border: &f.middleIn}
	outer := placed{border: &f.outer}
	back := placed{border: &f.middleOut}
	for i, o := range f.roots {
		p := &outer
		if i < cfg.InnerRegions {
			p = &inner
		}
		if !p.add(o) {
			return false
		}
		f.incoming[i+1]++
	}
	// Spread successful gates around the ring without requiring every region
	// to reach it. If needed, a component can host multiple destination gates.
	distinct := 0
	destinations := shuffled(back.border.candidates, rng)
	// On a four-neighbour grid a wave near an axis reaches the middle
	// ring more often. Defer some of those regions on the first pass.
	deferRoot := make([]bool, len(f.roots)+1)
	for j := cfg.InnerRegions; j < len(f.roots); j++ {
		axial := math.Cos(2 * f.roots[j].angle)
		deferRoot[j+1] = rng.Float64() < axial*axial
	}
	for pass := 0; pass < 3; pass++ {
		for _, o := range destinations {
			if len(back.points) == cfg.MiddleOuterDeep {
				break
			}
			id := f.owner[o.node]
			fresh := f.outgoing[id] == 0
			if pass == 0 && deferRoot[id] {
				continue
			}
			if pass < 2 && !fresh || fresh && distinct >= cfg.OuterThrough {
				continue
			}
			if back.add(o) {
				if fresh {
					distinct++
				}
				f.outgoing[id]++
			}
		}
	}
	if len(back.points) != cfg.MiddleOuterDeep {
		return false
	}
	for _, p := range []*placed{&inner, &outer} {
		total, deep, through, have := cfg.InnerGates, cfg.InnerDeep, cfg.InnerThrough, f.through
		if p == &outer {
			total, deep, through, have = cfg.OuterGates, cfg.OuterDeep, cfg.OuterThrough, distinct
		}
		more := shuffled(p.border.candidates, rng)
		// Prefer secondary entrances to any third entrance on a single component.
		for limit := 2; limit <= 6 && len(p.points) < deep; limit++ {
			for _, o := range more {
				id := f.owner[o.node]
				if f.incoming[id] >= limit {
					continue
				}
				success := f.connected[id] || f.outgoing[id] != 0
				if success && have >= through || !success && len(p.points)-have >= deep-through {
					continue
				}
				if p.add(o) {
					f.incoming[id]++
					if success {
						have++
					}
				}
			}
		}
		if len(p.points) != deep || have != through || !p.shorts(total, rng) {
			return false
		}
	}
	if !back.shorts(cfg.MiddleOuter, rng) {
		return false
	}
	f.destinations = make([][]int, len(f.roots)+1)
	for _, o := range back.points {
		if o.node != 0 {
			id := f.owner[o.node]
			f.destinations[id] = append(f.destinations[id], o.node)
		}
	}
	for _, p := range []*placed{&inner, &outer, &back} {
		for _, o := range p.points {
			f.connect(p.border, o)
		}
	}
	return true
}

func (p *placed) shorts(total int, rng *rand.Rand) bool {
	for _, o := range shuffled(p.border.pockets, rng) {
		if len(p.points) >= total {
			break
		}
		p.add(o)
	}
	return len(p.points) == total
}
