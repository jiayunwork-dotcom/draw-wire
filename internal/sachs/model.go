// Package sachs implements the Sachs upper-bound drawing-stress model for round
// wire.
//
// The drawing stress is
//
//	sigma_d = sigma_y * (1+B)/B * (1 - (d1/d0)^(2B))
//
// with the friction factor
//
//	B = mu / tan(alpha)
//
// where mu is the die-wire friction coefficient, alpha the semi-die angle, and
// sigma_y the flow (yield) stress of the material. When B tends to zero (no
// friction) the expression collapses to the ideal homogeneous stress
// sigma_d = sigma_y * epsilon.
package sachs

import (
	"errors"
	"math"

	"draw-wire/internal/geom"
)

// Friction holds the friction and die geometry that define the friction factor
// B = mu / tan(alpha).
type Friction struct {
	Mu       float64 // friction coefficient, must be >= 0
	DieAngle float64 // semi-die angle in radians, must be > 0
}

// Validate checks the friction and die-angle inputs.
//
// mu < 0 is invalid. A non-positive die angle is invalid because tan(alpha)
// would be zero or negative, making the friction factor undefined or negative.
func (f Friction) Validate() error {
	if f.Mu < 0 {
		return errors.New("friction coefficient must not be negative")
	}
	if f.DieAngle <= 0 {
		return errors.New("die semi-angle must be positive")
	}
	return nil
}

// Factor returns B = mu / tan(alpha). It assumes the friction has been
// validated. tan(alpha) is positive for a validated positive angle.
func (f Friction) Factor() (float64, error) {
	if err := f.Validate(); err != nil {
		return 0, err
	}
	return f.Mu / math.Tan(f.DieAngle), nil
}

// Stress computes the Sachs drawing stress for a single pass.
//
// sigmaY is the flow stress, geo the validated geometry, and f the friction.
// When the entry and exit diameters are equal the result is exactly zero
// regardless of friction. When B -> 0 the result approaches the ideal
// homogeneous stress sigma_y * epsilon.
func Stress(sigmaY float64, geo geom.Geometry, f Friction) (float64, error) {
	if sigmaY <= 0 {
		return 0, errors.New("flow stress must be positive")
	}
	// Equal diameters: zero reduction, zero stress. This boundary case is
	// handled before geometry validation so callers can rely on sigma_d == 0
	// for d0 == d1 even though such a pass is rejected at the input layer.
	if geo.ApproxEqual(1e-12) {
		return 0, nil
	}
	if err := geo.Validate(); err != nil {
		return 0, err
	}
	if err := f.Validate(); err != nil {
		return 0, err
	}
	B, err := f.Factor()
	if err != nil {
		return 0, err
	}
	ratio := geo.ExitDiameter / geo.EntryDiameter // in (0, 1)
	if B < 1e-9 {
		// Frictionless limit: sigma_d = sigma_y * epsilon.
		eps, err := geo.LogStrain()
		if err != nil {
			return 0, err
		}
		return sigmaY * eps, nil
	}
	term := math.Pow(ratio, 2.0*B)
	return sigmaY * (1.0+B)/B * (1.0 - term), nil
}

// Ideal returns the frictionless homogeneous stress sigma_y * epsilon, the
// lower bound of the Sachs model. It is exposed for comparison and reporting.
func Ideal(sigmaY float64, geo geom.Geometry) (float64, error) {
	if sigmaY <= 0 {
		return 0, errors.New("flow stress must be positive")
	}
	eps, err := geo.LogStrain()
	if err != nil {
		return 0, err
	}
	return sigmaY * eps, nil
}
