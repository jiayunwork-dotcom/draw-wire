package input

import "errors"

// MaterialPreset is a named set of reference properties for a common wire
// material. FlowStress is in MPa, DieAngleDeg a sensible default semi-die
// angle, and Mu a typical die-wire friction coefficient.
type MaterialPreset struct {
	Name        string
	FlowStress  float64
	DieAngleDeg float64
	Mu          float64
}

// Library holds a small catalogue of wire materials used to seed example specs.
var Library = map[string]MaterialPreset{
	"Cu-ETP":      {Name: "Cu-ETP", FlowStress: 70, DieAngleDeg: 6, Mu: 0.05},
	"Cu-HARD":     {Name: "Cu-HARD", FlowStress: 280, DieAngleDeg: 6, Mu: 0.05},
	"Al-1350":     {Name: "Al-1350", FlowStress: 60, DieAngleDeg: 8, Mu: 0.04},
	"Al-6201":     {Name: "Al-6201", FlowStress: 200, DieAngleDeg: 8, Mu: 0.04},
	"Steel-LC":    {Name: "Steel-LC", FlowStress: 350, DieAngleDeg: 6, Mu: 0.07},
	"Steel-HC":    {Name: "Steel-HC", FlowStress: 1200, DieAngleDeg: 6, Mu: 0.07},
	"Ti-Grade2":   {Name: "Ti-Grade2", FlowStress: 450, DieAngleDeg: 4, Mu: 0.10},
	"Ni-Alloy":    {Name: "Ni-Alloy", FlowStress: 500, DieAngleDeg: 6, Mu: 0.08},
}

// Preset returns the named preset or an error if it is unknown.
func Preset(name string) (MaterialPreset, error) {
	p, ok := Library[name]
	if !ok {
		return MaterialPreset{}, errors.New("unknown material preset: " + name)
	}
	return p, nil
}

// SpecFromPreset builds a one-pass spec from a preset and a single reduction
// from entry to exit diameter. It validates the diameters but not the preset
// fields (which are assumed sane); callers may still call Validate.
func SpecFromPreset(name string, entry, exit float64) (Spec, error) {
	p, err := Preset(name)
	if err != nil {
		return Spec{}, err
	}
	if entry <= 0 || exit <= 0 || exit >= entry {
		return Spec{}, errors.New("entry must exceed a positive exit diameter")
	}
	return Spec{
		Material:    p.Name,
		FlowStress:  p.FlowStress,
		DieAngleDeg: p.DieAngleDeg,
		Mu:          p.Mu,
		Passes:      []Pass{{EntryDiameter: entry, ExitDiameter: exit}},
	}, nil
}

// ListPresets returns the known preset names for help text.
func ListPresets() []string {
	out := make([]string, 0, len(Library))
	for k := range Library {
		out = append(out, k)
	}
	return out
}
