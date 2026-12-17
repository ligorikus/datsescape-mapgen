// Package arena defines the static map shared by the generator and server.
package arena

// Map is the complete static server input. It contains terrain, access
// restrictions and generation metadata. Dynamic match state belongs to the server.
type Map struct {
	Seed    uint64
	Attempt int
	Config  Config
	Tiles   Grid
	Spawns  []Spawn
	// Blocked cells on the outer edge that do not belong to an active pad.
	Inactive []Point
}

// Spawn describes one restricted start area and the positions a squad can use.
type Spawn struct {
	Area  []Point
	Slots []Point
}

// Grid is row-major at runtime and a list of ASCII rows in JSON.
type Grid []byte

const (
	W          = 823
	C          = W / 2
	N          = W * W
	Wall  byte = '#'
	Floor byte = '.'
	Exit  byte = 'E'
)

// Floor boundaries of the two circular lanes and starting areas.
const (
	MiddleRingInner = 196.56
	MiddleRingOuter = 200.90
	OuterRingInner  = 391.46
	StartRadius     = 395
)

type Point struct{ X, Y int }

func (p Point) Inside() bool { return p.X >= 0 && p.Y >= 0 && p.X < W && p.Y < W }

func (p Point) Index() int { return p.Y*W + p.X }

func At(i int) Point { return Point{i % W, i / W} }

func Center(i int) bool {
	x, y := i%W, i/W
	return x >= C-2 && x <= C+2 && y >= C-2 && y <= C+2
}

func Walkable(v byte) bool { return v == Floor || v == Exit }
