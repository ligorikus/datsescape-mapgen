package arena

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestGrid(t *testing.T) {
	g := Grid(bytes.Repeat([]byte{Wall}, N))
	for k := range g {
		if Center(k) {
			g[k] = Exit
		}
	}
	if err := g.Check(); err != nil {
		t.Fatal(err)
	}
	if err := g[:N-1].Check(); err == nil {
		t.Fatal("accepted a short map")
	}
	for _, tt := range []struct {
		k    int
		tile byte
	}{
		{W + 2, '?'}, {W, Floor}, {C*W + C, Floor}, {W + 3, Exit},
	} {
		before := g[tt.k]
		g[tt.k] = tt.tile
		if err := g.Check(); err == nil {
			t.Errorf("accepted tile %q at %v", tt.tile, At(tt.k))
		}
		g[tt.k] = before
	}
	if err := json.Unmarshal([]byte(`["..."]`), &g); err == nil {
		t.Fatal("accepted a short grid")
	}
}
