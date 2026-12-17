package validation

import (
	"math"
	"slices"

	"datsescape.local/mapgen/arena"
)

const W = arena.W
const C = arena.C
const N = arena.N

var steps = [...]int{1, -1, W, -W}
var radius [N]float64
var zone [N]byte
var cuts = [...]struct {
	name    string
	r, sign float64
	strip   []int
}{
	{"middleOuter", 201.9, 1, nil},
	{"middleInner", 195.55, -1, nil},
	{"outer", 390.45, -1, nil},
}

func init() {
	for i := range radius {
		r := math.Hypot(float64(i%W-C), float64(i/W-C))
		radius[i] = r
		if r < 194.55 {
			zone[i] = 1
		} else if r > 202.9 && r < 389.45 {
			zone[i] = 2
		}
		for j := range cuts {
			if math.Abs(r-cuts[j].r) <= 1 {
				cuts[j].strip = append(cuts[j].strip, i)
			}
		}
	}
}

// Topology contains the actual connections to compare against the generator's plan.
type Topology struct {
	Labels                    []int32
	Regions                   []Region
	inner, outer, middleOuter counts
	routes                    []gate
}

type Region struct {
	near, far               float64
	Exit                    bool
	Entrances, Destinations int
}

type counts struct{ total, deep, through int }

type gate struct {
	angle  float64
	inside []int // Floor tiles on the maze side of this entrance.
}

func round(x float64) float64 { return math.Round(x*1000) / 1000 }

// Components are cut at the borders of the measuring strips. The precondition
// for all flat-index BFS loops is a closed map edge, checked by Grid.Check.
func topology(g arena.Grid, q []int) Topology {
	var t Topology
	t.Labels = make([]int32, N)
	for start, z := range zone[:] {
		if z == 0 || t.Labels[start] != 0 || !arena.Walkable(g[start]) {
			continue
		}
		id := len(t.Regions) + 1
		reg := Region{near: W}
		q = append(q[:0], start)
		t.Labels[start] = int32(id)
		for a := 0; a < len(q); a++ {
			i := q[a]
			reg.near = min(reg.near, radius[i])
			reg.far = max(reg.far, radius[i])
			if arena.Center(i) {
				reg.Exit = true
			}
			for _, d := range steps {
				j := i + d
				if zone[j] == z && t.Labels[j] == 0 && arena.Walkable(g[j]) {
					q = append(q, j)
					t.Labels[j] = int32(id)
				}
			}
		}
		t.Regions = append(t.Regions, reg)
	}
	// First mark connections to the middle ring before classifying outer gates.
	seen := make([]bool, N)
	for _, cut := range cuts {
		var count counts
		for _, k := range cut.strip {
			if seen[k] || !arena.Walkable(g[k]) {
				continue
			}
			seen[k] = true
			q = append(q[:0], k)
			var ring, entry bool
			var x, y int
			var contact gate
			var ids []int
			for a := 0; a < len(q); a++ {
				i := q[a]
				x += i%W - C
				y += i/W - C
				for _, d := range steps {
					j := i + d
					if !arena.Walkable(g[j]) || seen[j] {
						continue
					}
					depth := (radius[j] - cut.r) * cut.sign
					switch {
					case depth < -1:
						ring = true
					case depth > 1:
						entry = true
						if cut.name == "middleInner" {
							contact.inside = append(contact.inside, j)
						}
						if id := int(t.Labels[j]); id != 0 && !slices.Contains(ids, id) {
							ids = append(ids, id)
						}
					default:
						seen[j] = true
						q = append(q, j)
					}
				}
			}
			if !ring || !entry {
				continue
			}
			count.total++
			var depth float64
			through := false
			for _, id := range ids {
				r := &t.Regions[id-1]
				if cut.name == "middleOuter" {
					r.Destinations++
					depth = max(depth, r.far-cut.r)
				} else {
					r.Entrances++
					depth = max(depth, cut.r-r.near)
					through = through || r.Exit || r.Destinations > 0
				}
			}
			if through {
				count.through++
				if cut.name == "middleInner" {
					contact.angle = round(math.Atan2(float64(y), float64(x)) * 180 / math.Pi)
					t.routes = append(t.routes, contact)
				}
			}
			if depth >= 8 {
				count.deep++
			}
		}
		switch cut.name {
		case "middleOuter":
			t.middleOuter = count
		case "middleInner":
			t.inner = count
		case "outer":
			t.outer = count
		}
	}
	return t
}
