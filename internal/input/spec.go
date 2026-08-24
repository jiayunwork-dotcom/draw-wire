// Package input defines the on-disk specification of a drawing case and the
// validation rules applied before any stress is computed.
//
// A Spec is a JSON document describing one or more passes: the entry and exit
// diameters, the material flow stress, the die semi-angle, and the friction
// coefficient. It is the unit consumed by the CLI "stress" subcommand.
package input

import (
	"encoding/json"
	"errors"
	"io"
	"os"
)

// Spec is a single drawing case as loaded from disk.
type Spec struct {
	Material    string  `json:"material"`
	FlowStress  float64 `json:"flow_stress"`  // sigma_y, MPa
	DieAngleDeg float64 `json:"die_angle_deg"` // semi-die angle in degrees
	Mu          float64 `json:"friction"`      // friction coefficient
	Passes      []Pass  `json:"passes"`
}

// Pass is one reduction stage within a multi-pass schedule.
type Pass struct {
	EntryDiameter float64 `json:"entry_diameter"`
	ExitDiameter  float64 `json:"exit_diameter"`
}

// FromReader decodes a Spec from a JSON reader.
func FromReader(r io.Reader) (Spec, error) {
	var s Spec
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&s); err != nil {
		return Spec{}, err
	}
	return s, nil
}

// FromFile loads a Spec from a JSON file path.
func FromFile(path string) (Spec, error) {
	f, err := os.Open(path)
	if err != nil {
		return Spec{}, err
	}
	defer f.Close()
	return FromReader(f)
}

// Validate checks the global spec fields and every pass.
//
// It rejects: flow stress <= 0, die angle <= 0, friction < 0, and any pass with
// d1 <= 0, d1 >= d0, or d0 <= 0. An empty pass list is rejected because there
// would be nothing to compute.
func (s Spec) Validate() error {
	if s.FlowStress <= 0 {
		return errors.New("flow stress must be positive")
	}
	if s.DieAngleDeg <= 0 {
		return errors.New("die angle must be positive")
	}
	if s.Mu < 0 {
		return errors.New("friction coefficient must not be negative")
	}
	if len(s.Passes) == 0 {
		return errors.New("at least one pass is required")
	}
	for i, p := range s.Passes {
		if p.EntryDiameter <= 0 {
			return errors.New("pass entry diameter must be positive")
		}
		if p.ExitDiameter <= 0 {
			return errors.New("pass exit diameter must be positive")
		}
		if p.ExitDiameter >= p.EntryDiameter {
			return errors.New("pass exit diameter must be smaller than entry diameter")
		}
		_ = i
	}
	return nil
}
