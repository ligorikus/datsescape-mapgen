package validation

import (
	"bytes"
	"testing"

	"datsescape.local/mapgen/arena"
)

func TestTurnAndSidePocket(t *testing.T) {
	g := arena.Grid(bytes.Repeat([]byte{'#'}, N))
	origin := C*W + C
	k := origin
	for _, leg := range []struct{ step, length int }{
		{1, 16}, {W, 8}, {1, 12}, {-W, 12}, {1, 8},
	} {
		for i := 0; i < leg.length; i++ {
			k += leg.step
			for _, offset := range []int{0, 1, W, W + 1} {
				g[k+offset] = arena.Floor
			}
		}
	}
	for y := -2; y <= 2; y++ {
		for x := -2; x <= 2; x++ {
			g[origin+y*W+x] = arena.Exit
		}
	}
	east := func() tunnel { return inspectTunnel(g, 1) }
	before := east()
	if !before.joined || before.pockets != 0 || !before.protected {
		t.Fatal("misread simple winding path", before)
	}
	// A shallow recess beyond the second bend is fine. Extending it
	// must fail without any change to the straight approach at E.
	b := origin + 10*W + 20
	g[b], g[b+1] = arena.Floor, arena.Floor
	if got := east(); got.pockets != 1 || !got.protected {
		t.Fatal("misread a one-cell recess", got)
	}
	g[b+W], g[b+W+1] = arena.Floor, arena.Floor
	if got := east(); got.protected {
		t.Fatal("accepted a branch after a bend", got)
	}
}

func TestShortDeadEnd(t *testing.T) {
	g := arena.Grid(bytes.Repeat([]byte{arena.Wall}, N))
	const origin = C*W + C + 80
	open := func(k int) {
		for _, offset := range []int{0, 1, W, W + 1} {
			g[k+offset] = arena.Floor
		}
	}
	for x := -10; x <= 10; x += 2 {
		open(origin + x)
	}
	// The first four cells lead north, then the spur turns east.
	open(origin - 2*W)
	elbow := origin - 4*W
	open(elbow)
	for n := 4; n <= 24; n += 4 {
		if got, _ := sideTree(g, origin, -W, 24, true); got != n {
			t.Fatalf("measured %d cells, expected %d", got, n)
		}
		open(elbow + n - 2)
		open(elbow + n)
	}
	if depth, _ := sideTree(g, origin, -W, 24, true); depth != 0 {
		t.Fatal("accepted a 28-cell spur")
	}
	// Shorten the stem and connect the tip back to the main path.
	for y := 0; y < 2; y++ {
		for x := 10; x < 26; x++ {
			g[elbow+y*W+x] = arena.Wall
		}
	}
	open(elbow + 8 + 2*W)
	if depth, _ := sideTree(g, origin, -W, 24, true); depth != 0 {
		t.Fatal("accepted a loop")
	}
	for _, offset := range []int{0, 1, W, W + 1} {
		g[elbow+8+2*W+offset] = arena.Wall
	}
	if depth, _ := sideTree(g, origin, -W, 24, true); depth != 12 {
		t.Fatal("restoring the wall should close the spur")
	}
	open(elbow - 2*W)
	open(elbow - 4*W)
	if depth, tail := sideTree(g, origin, -W, 24, true); depth != 12 || tail != 4 {
		t.Fatal("wrong fork lengths", depth, tail)
	}
	for i := 2; i <= 4; i += 2 {
		open(elbow - 4*W + i)
		open(elbow - 4*W - i)
	}
	if depth, _ := sideTree(g, origin, -W, 24, true); depth != 0 {
		t.Fatal("accepted a nested fork")
	}
}
