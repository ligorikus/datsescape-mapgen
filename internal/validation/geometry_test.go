package validation

import (
	"bytes"
	"testing"

	"datsescape.local/mapgen/arena"
)

func fillRect(g arena.Grid, x, y, width, height int) {
	for row := y; row < y+height; row++ {
		for col := x; col < x+width; col++ {
			g[row*W+col] = arena.Floor
		}
	}
}

func TestWholeRooms(t *testing.T) {
	// Deliberately off the usual lattice. A two-wide entrance on either
	// side must not extend the room's measured width.
	g := arena.Grid(bytes.Repeat([]byte{arena.Wall}, N))
	for i, size := range [][2]int{{4, 4}, {4, 6}, {6, 4}, {6, 6}} {
		x, y := C+30+16*i, C
		fillRect(g, x-4, y+1, 14, 2)
		fillRect(g, x, y, size[0], size[1])
	}
	if err := checkGeometry(g, nil); err != nil {
		t.Fatal(err)
	}
	for _, size := range [][2]int{{3, 3}, {4, 5}, {7, 6}, {4, 8}, {8, 4}, {10, 10}} {
		bad := append(arena.Grid(nil), g...)
		fillRect(bad, C+30, C+24, size[0], size[1])
		if err := checkGeometry(bad, nil); err == nil {
			t.Errorf("accepted room %v", size)
		}
	}
	fillRect(g, C+30, C+50, 4, 4)
	fillRect(g, C+32, C+50, 4, 3)
	if err := checkGeometry(g, nil); err == nil {
		t.Fatal("accepted L-shaped room")
	}
}

func TestMazeWidths(t *testing.T) {
	g := arena.Grid(bytes.Repeat([]byte{arena.Wall}, N))
	// The exit and single-file spawn paths are exempt.
	fillRect(g, C-2, C-2, 5, 5)
	fillRect(g, C, C+395, 1, 6)
	fillRect(g, C-1, C+401, 3, 3)
	fillRect(g, C+196, C, 6, 2)
	if err := checkGeometry(g, nil); err != nil {
		t.Fatal(err)
	}
	for _, shape := range []func(arena.Grid){
		func(m arena.Grid) { fillRect(m, C+30, C, 2, 2); fillRect(m, C+32, C+1, 2, 2) },
		func(m arena.Grid) { fillRect(m, C+193, C, 3, 1) },
		func(m arena.Grid) { fillRect(m, C+60, C, 2, 2); fillRect(m, C+61, C+1, 2, 2) },
	} {
		bad := append(arena.Grid(nil), g...)
		shape(bad)
		if err := checkGeometry(bad, nil); err == nil {
			t.Fatal("missed single-tile passage")
		}
	}
}
