// mapgen writes a single self-contained engine map as JSON.
package main

import (
	"encoding/json"
	"flag"
	"io"
	"log"
	"os"
	"path/filepath"

	"datsescape.local/mapgen"
)

func main() {
	log.SetFlags(0)
	seed := flag.Uint64("seed", 42, "map seed")
	out := flag.String("out", "", "new .json file (default stdout)")
	profile := flag.String("config", "", "JSON config overrides")
	level := flag.String("difficulty", "", "mixed (default), easy, normal or hard")
	outer := flag.String("outer-difficulty", "", "override the level between rings (mixed, easy, normal or hard)")
	pattern := flag.String("gate-pattern", "", "inner gate spacing: auto (default), regular, wide or paired")
	through := flag.Int("through", 0, "through entrances from middle ring to exit (3 or 4, automatic weights 25% / 75%)")
	flag.Parse()
	if *out != "" && filepath.Ext(*out) != ".json" {
		log.Fatal("expected a .json output file")
	}
	cfg := mapgen.TrainingConfig(*seed)
	if *profile != "" {
		f, err := os.Open(*profile)
		if err != nil {
			log.Fatal(err)
		}
		d := json.NewDecoder(f)
		d.DisallowUnknownFields()
		err = d.Decode(&cfg)
		if err == nil && d.Decode(new(any)) != io.EOF {
			log.Fatal("trailing data in config")
		}
		f.Close()
		if err != nil {
			log.Fatal(err)
		}
	}
	if *level != "" {
		cfg.Difficulty = *level
	}
	if *outer != "" {
		cfg.OuterDifficulty = *outer
	}
	if *pattern != "" {
		cfg.GatePattern = *pattern
	}
	if *through != 0 {
		cfg.InnerThrough = *through
	}
	m, err := mapgen.Generate(*seed, cfg)
	if err != nil {
		log.Fatal(err)
	}
	data, err := json.Marshal(m)
	if err != nil {
		log.Fatal(err)
	}
	if *out == "" {
		_, err = os.Stdout.Write(data)
	} else {
		err = writeNew(*out, data)
	}
	if err != nil {
		log.Fatal(err)
	}
}
