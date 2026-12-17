package mapgen

import (
	"fmt"
	"os"

	"datsescape.local/mapgen/arena"
	"datsescape.local/mapgen/internal/validation"
)

// LoadFile reads a saved JSON arena and validates it without regenerating
// terrain from its seed. A failed load never returns a partial map.
func LoadFile(path string) (arena.Map, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return arena.Map{}, err
	}
	m, err := validation.DecodeJSON(data)
	if err != nil {
		return arena.Map{}, fmt.Errorf("load map %q: %w", path, err)
	}
	return m, nil
}
