// Package validation checks the final map independently of how it was built.
package validation

import (
	"encoding/json"
	"fmt"
	"slices"

	"datsescape.local/mapgen/arena"
)

// Check applies the same rules to a generated map and a map loaded from disk.
// It returns region labels so the generator can verify its intended layout.
func Check(m arena.Map) (Topology, error) {
	if err := m.Tiles.Check(); err != nil {
		return Topology{}, err
	}
	return checkLayout(m)
}

// DecodeJSON validates a saved map. Grid.UnmarshalJSON already checks the
// tiles, so only a missing grid needs to be handled before traversing it.
func DecodeJSON(data []byte) (arena.Map, error) {
	var m arena.Map
	if err := json.Unmarshal(data, &m); err != nil {
		return arena.Map{}, err
	}
	if m.Tiles == nil {
		return arena.Map{}, fmt.Errorf("missing terrain grid")
	}
	if _, err := checkLayout(m); err != nil {
		return arena.Map{}, err
	}
	return m, nil
}

func checkLayout(m arena.Map) (Topology, error) {
	q := make([]int, 0, N)
	if err := checkGeometry(m.Tiles, q); err != nil {
		return Topology{}, fmt.Errorf("invalid maze geometry: %w", err)
	}
	t := topology(m.Tiles, q)
	if err := t.checkGates(m.Config); err != nil {
		return Topology{}, err
	}
	if err := checkTunnels(m.Tiles, m.Config); err != nil {
		return Topology{}, err
	}
	if err := checkRoutes(m.Tiles, t.routes, q); err != nil {
		return Topology{}, err
	}
	if err := access(m, q); err != nil {
		return Topology{}, err
	}
	return t, nil
}

func (t Topology) checkGates(cfg arena.Config) error {
	if t.inner.deep <= t.inner.through || t.outer.through == 0 || t.outer.deep <= t.outer.through {
		return fmt.Errorf("need both through paths and long dead ends")
	}
	if t.inner.through != 3 && t.inner.through != 4 {
		return fmt.Errorf("expected 3 or 4 through entrances, got %d", t.inner.through)
	}
	if t.inner != (counts{cfg.InnerGates, cfg.InnerDeep, cfg.InnerThrough}) ||
		t.outer != (counts{cfg.OuterGates, cfg.OuterDeep, cfg.OuterThrough}) ||
		t.middleOuter.total != cfg.MiddleOuter || t.middleOuter.deep != cfg.MiddleOuterDeep {
		return fmt.Errorf("gate mismatch %v %v %v", t.inner, t.outer, t.middleOuter)
	}
	if !arena.FixedDifficulty(cfg.Difficulty) || !arena.FixedDifficulty(cfg.OuterDifficulty) || !arena.FixedGatePattern(cfg.GatePattern) {
		return fmt.Errorf("invalid difficulty or gate pattern")
	}

	// Measure the clockwise gap across ±180° as well as the interior gaps.
	angles := make([]float64, len(t.routes))
	for i, g := range t.routes {
		angles[i] = g.angle
	}
	slices.Sort(angles)
	lo, hi := cfg.GateGapBounds()
	prev := angles[len(angles)-1] - 360
	smallest, largest := 360.0, 0.0
	for _, angle := range angles {
		gap := round(angle - prev)
		if gap < lo || gap > hi {
			return fmt.Errorf("inner through-gate gap %.3f°, expected %.0f° to %.0f°", gap, lo, hi)
		}
		smallest, largest = min(smallest, gap), max(largest, gap)
		prev = angle
	}
	if cfg.GatePattern == arena.Paired && smallest > 32 {
		return fmt.Errorf("missing pair of neighbouring gates")
	}
	if cfg.GatePattern == arena.Wide && largest < hi-24 {
		return fmt.Errorf("missing wide gate interval")
	}
	return nil
}
