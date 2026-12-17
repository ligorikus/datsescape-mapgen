package arena

import (
	"encoding/json"
	"fmt"
)

// Check verifies the tile set, closed border and central exit.
func (g Grid) Check() error {
	if len(g) != N {
		return fmt.Errorf("need %d cells, got %d", N, len(g))
	}
	for i, v := range g {
		if v != Wall && !Walkable(v) {
			return fmt.Errorf("bad tile %q at %v", v, At(i))
		}
		if Walkable(v) && (i%W == 0 || i%W == W-1 || i < W || i >= N-W) {
			return fmt.Errorf("open border at %v", At(i))
		}
		if (v == Exit) != Center(i) {
			return fmt.Errorf("invalid exit at %v", At(i))
		}
	}
	return nil
}

func (g Grid) MarshalJSON() ([]byte, error) {
	if err := g.Check(); err != nil {
		return nil, err
	}
	rows := make([]string, W)
	for y := range rows {
		rows[y] = string(g[y*W : (y+1)*W])
	}
	return json.Marshal(rows)
}

func (g *Grid) UnmarshalJSON(b []byte) error {
	var rows []string
	if err := json.Unmarshal(b, &rows); err != nil {
		return err
	}
	if len(rows) != W {
		return fmt.Errorf("expected %d rows", W)
	}
	out := make(Grid, 0, N)
	for _, s := range rows {
		if len(s) != W {
			return fmt.Errorf("expected row length %d", W)
		}
		out = append(out, s...)
	}
	if err := out.Check(); err != nil {
		return err
	}
	*g = out
	return nil
}
