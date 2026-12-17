package mapgen_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"datsescape.local/mapgen"
	"datsescape.local/mapgen/arena"
)

func TestLoadFile(t *testing.T) {
	const seed uint64 = 1<<63 + 42
	m, err := mapgen.Generate(seed, mapgen.TrainingConfig(seed))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "arena.json")
	load := func(data []byte) (arena.Map, error) {
		t.Helper()
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
		return mapgen.LoadFile(path)
	}
	encode := func(m arena.Map) []byte {
		t.Helper()
		data, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}

	// A stored arena is authoritative, including the order of its pads.
	m.Spawns[0], m.Spawns[1] = m.Spawns[1], m.Spawns[0]
	data := encode(m)
	got, err := load(data)
	if err != nil || !reflect.DeepEqual(got, m) {
		t.Fatal("loaded arena differs from saved data", err)
	}
	noSpawns := m
	noSpawns.Spawns = nil
	broken, err := mapgen.Generate(42, mapgen.TrainingConfig(42))
	if err != nil {
		t.Fatal(err)
	}
	broken.Tiles[arena.Point{X: 673, Y: 411}.Index()] = arena.Floor
	for name, input := range map[string][]byte{
		"empty":               []byte("{}"),
		"one-cell passage":    encode(broken),
		"missing spawn masks": encode(noSpawns),
		"truncated":           data[:len(data)-1],
		"second object":       append(data, '{', '}'),
	} {
		if got, err := load(input); err == nil || !reflect.DeepEqual(got, arena.Map{}) {
			t.Errorf("%s: expected error and no partial map, got %v", name, err)
		}
	}
}
