package validation

import (
	"fmt"

	"datsescape.local/mapgen/arena"
)

// Check the shortest path from each through gate without returning to the
// middle ring. Distance zero means unseen, so exit tiles start at one.
func checkRoutes(g arena.Grid, gates []gate, q []int) error {
	dist := make([]int32, N)
	for y := C - 2; y <= C+2; y++ {
		for x := C - 2; x <= C+2; x++ {
			k := y*W + x
			dist[k] = 1
			q = append(q, k)
		}
	}
	for i := 0; i < len(q); i++ {
		k := q[i]
		for _, d := range steps {
			j := k + d
			if zone[j] == 1 && dist[j] == 0 && arena.Walkable(g[j]) {
				dist[j] = dist[k] + 1
				q = append(q, j)
			}
		}
	}
	for _, gate := range gates {
		best, steps := -1, N
		for _, k := range gate.inside {
			if dist[k] > 0 && int(dist[k])-1 < steps {
				best, steps = k, int(dist[k])-1
			}
		}
		if best < 0 {
			return fmt.Errorf("no route from gate at %.3f°", gate.angle)
		}
		x, y := best%W-C, best/W-C
		extra := steps - max(0, x-2, -x-2) - max(0, y-2, -y-2)
		if extra < 45 || extra > 106 {
			return fmt.Errorf("detour at %.3f°: %d extra steps, expected 45 to 106", gate.angle, extra)
		}
	}
	return nil
}
