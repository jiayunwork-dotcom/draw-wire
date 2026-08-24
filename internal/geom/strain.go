// Package geom provides geometric quantities for round-wire drawing.
//
// Drawing reduces the wire diameter from an entry value d0 to an exit value
// d1. The homogeneous logarithmic (true) strain is the basis for the ideal
// deformation work, while the area reduction ratio is used for reporting and
// for the simplified linear strain that some textbooks quote.
package geom

import (
	"errors"
	"math"
)

// Geometry holds the entry and exit diameters of a single drawing pass.
type Geometry struct {
	EntryDiameter float64
	ExitDiameter  float64
}

// Validate checks that the geometry is a real reduction.
//
// d1 <= 0 is invalid (no material leaves the die), d1 >= d0 means the wire is
// not reduced, and the entry diameter must be strictly positive. The model
// layer (sachs.Stress) still returns zero stress for the exact d0 == d1
// boundary, but a case file must describe an actual reduction and therefore
// rejects d1 >= d0 at the input layer.
func (g Geometry) Validate() error {
	if g.EntryDiameter <= 0 {
		return errors.New("entry diameter must be positive")
	}
	if g.ExitDiameter <= 0 {
		return errors.New("exit diameter must be positive")
	}
	if g.ExitDiameter >= g.EntryDiameter {
		return errors.New("exit diameter must be smaller than entry diameter")
	}
	return nil
}

// LogStrain returns the homogeneous logarithmic strain of the pass.
//
// It is defined as epsilon = 2 * ln(d0 / d1). When d0 == d1 the result is
// exactly zero (no reduction, no work). The function assumes the geometry has
// already been validated; an invalid geometry yields an error.
func (g Geometry) LogStrain() (float64, error) {
	if err := g.Validate(); err != nil {
		return 0, err
	}
	ratio := g.EntryDiameter / g.ExitDiameter
	return 2.0 * math.Log(ratio), nil
}

// LinearStrain returns the simplified linear strain (d0-d1)/d0.
//
// This is NOT the logarithmic strain used by the Sachs model. It is provided
// only for comparison and reporting: for any real reduction the linear strain
// underestimates the true (logarithmic) strain.
func (g Geometry) LinearStrain() (float64, error) {
	if err := g.Validate(); err != nil {
		return 0, err
	}
	return (g.EntryDiameter - g.ExitDiameter) / g.EntryDiameter, nil
}

// AreaReduction returns the fractional reduction in cross-sectional area
// r = 1 - (d1/d0)^2, a value in the open interval (0, 1) for a real pass.
func (g Geometry) AreaReduction() (float64, error) {
	if err := g.Validate(); err != nil {
		return 0, err
	}
	ratio := g.ExitDiameter / g.EntryDiameter
	return 1.0 - ratio*ratio, nil
}

// DiameterRatio returns d1/d0 (always in (0, 1) for a valid pass).
func (g Geometry) DiameterRatio() (float64, error) {
	if err := g.Validate(); err != nil {
		return 0, err
	}
	return g.ExitDiameter / g.EntryDiameter, nil
}
