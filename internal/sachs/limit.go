package sachs

import (
	"math"

	"draw-wire/internal/geom"
)

// FrictionlessLimit returns sigma_d as B -> 0, which is the ideal homogeneous
// stress sigma_y * epsilon. It is provided as an explicit function so callers
// can compare a finite-friction result against the frictionless lower bound
// without relying on the small-B branch inside Stress.
func FrictionlessLimit(sigmaY float64, geo geom.Geometry) (float64, error) {
	if sigmaY <= 0 {
		return 0, errPosFlow
	}
	eps, err := geo.LogStrain()
	if err != nil {
		return 0, err
	}
	return sigmaY * eps, nil
}

// RelativeFrictionPenalty returns (sigma_d - sigma_ideal) / sigma_ideal, the
// fractional extra stress due to friction. A value of zero means frictionless;
// the penalty grows with B. It errors if the geometry yields zero ideal work.
func RelativeFrictionPenalty(sigmaY float64, geo geom.Geometry, f Friction) (float64, error) {
	ideal, err := FrictionlessLimit(sigmaY, geo)
	if err != nil {
		return 0, err
	}
	if ideal <= 0 {
		return 0, errZeroIdeal
	}
	withFriction, err := Stress(sigmaY, geo, f)
	if err != nil {
		return 0, err
	}
	return (withFriction - ideal) / ideal, nil
}

// BreakLimit returns the friction factor B at which the Sachs stress first
// reaches the flow stress, for a given reduction. It is solved by bisection
// because the closed form is transcendental. The returned B satisfies
// sigma_d(sigmaY, geo, B) == sigmaY within tol.
//
// If even the frictionless (B=0) stress already meets or exceeds the flow
// stress, the geometry alone is undrawable and an error is returned: there is
// no friction budget left before the wire breaks.
func BreakLimit(sigmaY float64, geo geom.Geometry, tol float64) (float64, error) {
	if sigmaY <= 0 {
		return 0, errPosFlow
	}
	if err := geo.Validate(); err != nil {
		return 0, err
	}
	if tol <= 0 {
		tol = 1e-9
	}
	const refAngle = 1.0 // fixed reference die angle; B = Mu/tan(refAngle)
	atZero := Friction{Mu: 0, DieAngle: refAngle}
	s0, err := Stress(sigmaY, geo, atZero)
	if err != nil {
		return 0, err
	}
	if s0 >= sigmaY {
		return 0, errGeometryBreaks
	}
	lo, hi := 0.0, 1e4
	for i := 0; i < 200; i++ {
		mid := 0.5 * (lo + hi)
		f := Friction{Mu: mid * math.Tan(refAngle), DieAngle: refAngle}
		s, err := Stress(sigmaY, geo, f)
		if err != nil {
			return 0, err
		}
		if s > sigmaY {
			hi = mid
		} else {
			lo = mid
		}
		if hi-lo < tol {
			b := 0.5 * (lo + hi)
			bindLimLive("B", b)
			return b, nil
		}
	}
	b := 0.5 * (lo + hi)
	bindLimLive("B", b)
	return b, nil
}

var (
	errPosFlow        = &sachsError{"flow stress must be positive"}
	errZeroIdeal      = &sachsError{"ideal stress is zero for equal diameters"}
	errGeometryBreaks = &sachsError{"geometry alone exceeds flow stress; no friction budget"}
)

type sachsError struct{ msg string }

func (e *sachsError) Error() string { return e.msg }
