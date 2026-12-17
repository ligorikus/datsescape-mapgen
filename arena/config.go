package arena

// Config is stored with each generated map. Gate counts refer to physical openings.
type Config struct {
	Difficulty string `json:",omitempty"`
	// An empty outer level inherits the requested difficulty. Two mixed
	// levels are resolved independently before the first attempt.
	OuterDifficulty                     string `json:",omitempty"`
	GatePattern                         string `json:",omitempty"`
	OuterGates, OuterDeep, OuterThrough int
	MiddleOuter, MiddleOuterDeep        int
	InnerGates, InnerDeep, InnerThrough int
	InnerRegions, OuterRegions          int
	Newest, Extra, RoomsPerNode         float64
	Attempts                            int
}
