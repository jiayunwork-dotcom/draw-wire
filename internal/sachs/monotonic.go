package sachs

import (
	"draw-wire/internal/geom"
)

// Monotonicity checks document the cross-derivative behaviour of the model and
// provide reusable helpers for callers and tests:
//
//   - reducing d1 only (d1 smaller) increases both epsilon and sigma_d
//   - increasing mu only increases sigma_d
//   - increasing the die angle only (mu fixed) decreases sigma_d because the
//     friction factor B = mu/tan(alpha) weakens
//
// These functions return the two stresses so a caller can assert the direction
// of change without recomputing geometry.

// CompareDiameter returns the drawing stresses for two exit diameters, keeping
// every other parameter fixed. It returns sigma(d1) and sigma(d1Smaller) where
// d1Smaller < d1, so the second value must be greater (more reduction -> more
// stress).
func CompareDiameter(sigmaY float64, geo geom.Geometry, f Friction, d1Smaller float64) (float64, float64, error) {
	if d1Smaller >= geo.ExitDiameter {
		return 0, 0, errDiameterOrder
	}
	if d1Smaller <= 0 {
		return 0, 0, errDiameterPositive
	}
	smallerGeo := geom.Geometry{EntryDiameter: geo.EntryDiameter, ExitDiameter: d1Smaller}
	a, err := Stress(sigmaY, geo, f)
	if err != nil {
		return 0, 0, err
	}
	b, err := Stress(sigmaY, smallerGeo, f)
	if err != nil {
		return 0, 0, err
	}
	return a, b, nil
}

// CompareFriction returns the drawing stresses for two friction coefficients,
// keeping geometry and die angle fixed. It returns sigma(mu) and sigma(muLarger)
// where muLarger > mu, so the second value must be greater.
func CompareFriction(sigmaY float64, geo geom.Geometry, f Friction, muLarger float64) (float64, float64, error) {
	if muLarger <= f.Mu {
		return 0, 0, errFrictionOrder
	}
	largerF := Friction{Mu: muLarger, DieAngle: f.DieAngle}
	a, err := Stress(sigmaY, geo, f)
	if err != nil {
		return 0, 0, err
	}
	b, err := Stress(sigmaY, geo, largerF)
	if err != nil {
		return 0, 0, err
	}
	return a, b, nil
}

// CompareAngle returns the drawing stresses for two die angles, keeping
// geometry and friction fixed. It returns sigma(alpha) and sigma(alphaLarger)
// where alphaLarger > alpha, so the second value must be smaller (weaker
// friction term).
func CompareAngle(sigmaY float64, geo geom.Geometry, f Friction, alphaLarger float64) (float64, float64, error) {
	if alphaLarger <= f.DieAngle {
		return 0, 0, errAngleOrder
	}
	largerF := Friction{Mu: f.Mu, DieAngle: alphaLarger}
	a, err := Stress(sigmaY, geo, f)
	if err != nil {
		return 0, 0, err
	}
	b, err := Stress(sigmaY, geo, largerF)
	if err != nil {
		return 0, 0, err
	}
	if b > a {
		return 0, 0, errAngleMonotonic
	}
	return a, b, nil
}

var (
	errDiameterOrder    = &orderError{"d1Smaller must be smaller than the reference exit diameter"}
	errDiameterPositive = &orderError{"d1Smaller must be positive"}
	errFrictionOrder    = &orderError{"muLarger must be larger than the reference friction"}
	errAngleOrder       = &orderError{"alphaLarger must be larger than the reference die angle"}
	errAngleMonotonic   = &orderError{"larger die angle must not increase drawing stress"}
)

type orderError struct{ msg string }

func (e *orderError) Error() string { return e.msg }
