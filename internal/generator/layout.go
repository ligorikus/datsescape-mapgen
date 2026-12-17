package generator

import (
	"math"
	"math/rand/v2"
	"slices"
	"sync"

	"datsescape.local/mapgen/arena"
)

const w = arena.W
const c = arena.C
const n = arena.N

var dirs = [4]int{1, -1, w, -w}
var square = [4]int{0, 1, w, w + 1}

type node struct {
	k         int
	adjacent  [4]int
	r         float64
	costScale float64
}
type opening struct {
	node, cell, step int
	angle            float64
}
type border struct {
	radius              float64
	towardCenter        bool // travel direction from the maze to the ring
	candidates, pockets []opening
}
type geometry struct {
	nodes                      []node // zero is a sentinel for a missing neighbour
	centerNode                 int
	middleIn, middleOut, outer border
	base                       arena.Grid
	spawns                     []arena.Spawn
	inactive                   []arena.Point
}

// Only read-only geometry is shared. Each Generate call builds its own forest.
var layout = sync.OnceValue(buildLayout)

func radial(k int, delta float64) float64 {
	return math.Hypot(float64(k%w-c)+delta, float64(k/w-c)+delta)
}

func angle(k int, delta float64) float64 {
	return math.Atan2(float64(k/w-c)+delta, float64(k%w-c)+delta)
}

// A horizontal/vertical cut can move several cells along the ring relative
// to its root. Reserve space at the crossing, not at the lattice node.
func (b *border) opening(id, k int, delta float64) opening {
	step := dominant(k, delta, b.towardCenter)
	j := k
	for math.Abs(radial(j+step, delta)-b.radius) < math.Abs(radial(j, delta)-b.radius) {
		j += step
	}
	return opening{id, k, step, angle(j, delta)}
}

func buildLayout() *geometry {
	g := &geometry{base: make(arena.Grid, n), nodes: []node{{}}}
	g.middleIn.radius = 195.55
	g.middleOut.radius = 201.90
	g.middleOut.towardCenter = true
	g.outer.radius = 390.45
	for i := range g.base {
		r := radial(i, 0)
		switch {
		case arena.Center(i):
			g.base[i] = arena.Exit
		case r >= arena.MiddleRingInner && r < arena.MiddleRingOuter || r >= arena.OuterRingInner && r < arena.StartRadius:
			g.base[i] = arena.Floor
		default:
			g.base[i] = arena.Wall
		}
		for _, b := range []*border{&g.middleIn, &g.middleOut, &g.outer} {
			depth := b.radius - r
			if b.towardCenter {
				depth = -depth
			}
			if depth > 1 && depth < 1.30 {
				b.pockets = append(b.pockets, b.opening(0, i, 0))
			}
		}
	}
	g.spawns, g.inactive = buildSpawns(g.base)
	lookup := make([]int, n)
	for y := 3; y < w-1; y += 4 {
		for x := 3; x < w-1; x += 4 {
			k := y*w + x
			r := radial(k, .5)
			if r > 386 || r > 192 && r < 205 {
				continue
			}
			lookup[k] = len(g.nodes)
			// Four-way growth takes more lattice steps along diagonals.
			// The sin²(2θ) term smooths the correction around both axes.
			diagonal := 2 * (float64(x-c) + .5) * (float64(y-c) + .5) / (r * r)
			adjust := .18
			if r > 200 {
				adjust = .28
			}
			g.nodes = append(g.nodes, node{k: k, r: r, costScale: 1 - adjust*diagonal*diagonal})
		}
	}
	g.centerNode = lookup[c*w+c]
	for id := 1; id < len(g.nodes); id++ {
		p := &g.nodes[id]
		for j, d := range dirs {
			p.adjacent[j] = lookup[p.k+4*d]
		}
		for _, b := range []*border{&g.middleIn, &g.middleOut, &g.outer} {
			if math.Abs(p.r-b.radius) > 10 {
				continue
			}
			step := dominant(p.k, .5, b.towardCenter)
			if lookup[p.k+4*step] == 0 {
				b.candidates = append(b.candidates, b.opening(id, p.k, .5))
			}
		}
	}
	return g
}

func dominant(k int, delta float64, inward bool) int {
	x := float64(k%w-c) + delta
	y := float64(k/w-c) + delta
	d := 1
	if math.Abs(y) >= math.Abs(x) {
		x = y
		d = w
	}
	if (x < 0) != inward {
		d = -d
	}
	return d
}

func (b *border) roots(count int, rng *rand.Rand) []opening {
	result := make([]opening, count)
	phase := rng.Float64()
	for i := range result {
		target := 2 * math.Pi * ((float64(i) + phase + .5*(rng.Float64()-.5)) / float64(count))
		result[i] = b.nearest(target)
	}
	return result
}

func (b *border) nearest(target float64) opening {
	var result opening
	best := math.Inf(1)
	for _, o := range b.candidates {
		a := math.Abs(math.Remainder(o.angle-target, 2*math.Pi))
		if a < best {
			best, result = a, o
		}
	}
	return result
}

// For unusual layouts rotate a set of adjacent quadrants as a group.
// The two closest entrances still belong to separate tunnel axes.
func throughAngles(cfg arena.Config, rng *rand.Rand) ([]float64, []int) {
	through := cfg.InnerThrough
	phase := 2 * math.Pi * rng.Float64()
	step := 2 * math.Pi / float64(through)
	jitter := float64(cfg.GateJitter()) * math.Pi / 180
	if cfg.GatePattern != arena.Regular {
		step = math.Pi / 2
		phase = math.Round(phase/step) * step
	}
	angles := make([]float64, through+1)
	axes := make([]int, through)
	clockwise := [...]int{0, 2, 1, 3}
	for i := 0; i < through; i++ {
		base := phase + float64(i)*step
		quadrant := math.Round(base / (math.Pi / 2))
		axes[i] = clockwise[int(quadrant)%4]
		center := quadrant * math.Pi / 2
		switch cfg.GatePattern {
		case arena.Wide:
			// Shift the first and last gates inward. Leave an empty
			// arc of about 210° with three gates, 150° with four.
			offset := 20*rng.Float64() - 10
			if i == 0 || i == through-1 {
				offset = 15*float64(through-2) + offset/2
				if i != 0 {
					offset = -offset
				}
			}
			angles[i] = center + offset*math.Pi/180
		case arena.Paired:
			offset := 24*rng.Float64() - 12
			if i < 2 {
				offset = 30 + 7*rng.Float64()
				if i == 1 {
					offset = -offset
				}
			}
			angles[i] = center + offset*math.Pi/180
		default:
			lo, hi := max(center-math.Pi/4, base-jitter), min(center+math.Pi/4, base+jitter)
			angles[i] = lo + rng.Float64()*(hi-lo)
		}
	}
	angles[through] = angles[0] + 2*math.Pi
	return angles, axes
}

// Distribute decoys in proportion to arc length so a short arc isn't overcrowded.
func (f *forest) innerRoots(cfg arena.Config, rng, special *rand.Rand) {
	count, through := cfg.InnerRegions, cfg.InnerThrough
	angles, axes := throughAngles(cfg, rng)
	// Select at most one winding route. This draw only depends on the
	// seed, so a failed placement cannot turn a rare map into a regular one.
	if special.IntN(10) == 0 {
		f.arms[axes[special.IntN(through)]].winding = true
	}
	for i, axis := range axes {
		f.arms[axis].root = len(f.roots) + 1
		f.roots = append(f.roots, f.middleIn.nearest(angles[i]))
		end := int(math.Round((angles[i+1] - angles[0]) * float64(count) / (2 * math.Pi)))
		end = min(max(end, len(f.roots)), count-(through-i-1))
		spacing := (angles[i+1] - angles[i]) / float64(end-len(f.roots)+1)
		for j := 1; len(f.roots) < end; j++ {
			target := angles[i] + (float64(j)+.5*(rng.Float64()-.5))*spacing
			f.roots = append(f.roots, f.middleIn.nearest(target))
		}
	}
}

func shuffled[T any](items []T, r *rand.Rand) []T {
	out := slices.Clone(items)
	r.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out
}
