package generator

import (
	"math/rand/v2"

	"datsescape.local/mapgen/arena"
)

// A forest holds the mutable state of one attempt. Region IDs start at
// one. Zero marks unclaimed nodes and -1 reserves the central tunnels.
type forest struct {
	*geometry
	difficulty string
	owner      []int // region of each lattice node
	roots      []opening
	connected  []bool
	arms       [4]arm
	through    int
	grid       arena.Grid
	// The planned incidences are compared with the final raster.
	incoming, outgoing []int
	destinations       [][]int
}

func (f *forest) claimRoots() bool {
	f.incoming = make([]int, len(f.roots)+1)
	f.outgoing = make([]int, len(f.roots)+1)
	for j, o := range f.roots {
		if f.owner[o.node] != 0 {
			return false
		}
		f.owner[o.node] = j + 1
	}
	return true
}

// A simultaneous wave starts at each expandable entrance. Traversal cost is a positive
// property of the destination node, so the first wave to enqueue it wins.
// Integer distance buckets keep growth linear in the size of the graph.
func (f *forest) growRegions(rng *rand.Rand) bool {
	queue := [][]int{{}}
	// Only the decoy regions and the outer maze can spread sideways.
	for j, o := range f.roots {
		if !f.connected[j+1] {
			queue[0] = append(queue[0], o.node)
		}
	}
	for t := 0; t < len(queue); t++ {
		for _, i := range queue[t] {
			for _, next := range f.nodes[i].adjacent {
				if next == 0 || f.owner[next] != 0 {
					continue
				}
				// A larger base cost keeps a fast neighbour from cutting
				// off a decoy after just a few lucky steps.
				cost := 7 + rng.IntN(18)
				if f.nodes[next].r > 200 {
					cost += 3
				}
				arrival := t + int(float64(cost)*f.nodes[next].costScale+.5)
				for len(queue) <= arrival {
					queue = append(queue, nil)
				}
				f.owner[next] = f.owner[i]
				queue[arrival] = append(queue[arrival], next)
			}
		}
	}
	// Bends on neighbouring arms can enclose an unclaimed island.
	for _, owner := range f.owner[1:] {
		if owner == 0 {
			return false
		}
	}
	return true
}
