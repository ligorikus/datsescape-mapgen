package generator

import (
	"fmt"

	"datsescape.local/mapgen/internal/validation"
)

func (f *forest) checkConnections(r validation.Topology) error {
	// Check every node, not only the number of openings. A room cannot silently
	// merge two regions even if the total number of gates happens to match.
	seen := make([]bool, len(r.Regions)+1)
	actual := make([]int32, len(f.roots)+1)
	for j, o := range f.roots {
		id := r.Labels[o.cell]
		if f.connected[j+1] {
			if id == 0 || !r.Regions[id-1].Exit || r.Regions[id-1].Entrances != f.through {
				return fmt.Errorf("incorrect central connection")
			}
			seen[id] = true
			actual[j+1] = id
			continue
		}
		if id == 0 || seen[id] {
			return fmt.Errorf("region lost or merged")
		}
		seen[id] = true
		actual[j+1] = id
		reg := r.Regions[id-1]
		if reg.Entrances != f.incoming[j+1] || reg.Destinations != f.outgoing[j+1] || reg.Exit {
			return fmt.Errorf("region incidence mismatch")
		}
	}
	for i, p := range f.nodes[1:] {
		if f.owner[i+1] < 0 {
			if r.Labels[p.k] != r.Labels[c*w+c] {
				return fmt.Errorf("broken tunnel")
			}
			continue
		}
		if actual[f.owner[i+1]] != r.Labels[p.k] {
			return fmt.Errorf("split region")
		}
	}
	return nil
}
