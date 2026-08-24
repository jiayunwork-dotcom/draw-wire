package ideal

import (
	"errors"
	"math"

	"draw-wire/internal/geom"
)

// Power estimates the drawing power P = w * Q for a volumetric flow rate Q
// (volume per unit time). w is the specific work per unit volume. The friction
// factor k scales the ideal work to an effective work: k == 1 means frictionless
// and k > 1 accounts for friction plus redundant deformation. Callers must pass
// k >= 1.
func Power(sigmaY float64, geo geom.Geometry, flowRate float64, k float64) (float64, error) {
	if k < 1 {
		return 0, errKBelowOne
	}
	if flowRate <= 0 {
		return 0, errNonPositiveFlow
	}
	w, err := Work(sigmaY, geo)
	if err != nil {
		return 0, err
	}
	return w * k * flowRate, nil
}

// VolumeRate returns the volumetric flow rate Q = v * A for a wire speed v and
// exit cross-section area A = pi/4 * d1^2. It is used to turn a specific work
// into a power.
func VolumeRate(wireSpeed float64, exitDiameter float64) (float64, error) {
	if wireSpeed <= 0 {
		return 0, errNonPositiveSpeed
	}
	if exitDiameter <= 0 {
		return 0, errors.New("exit diameter must be positive")
	}
	a := math.Pi / 4.0 * exitDiameter * exitDiameter
	return wireSpeed * a, nil
}

// CompareLinearVsLog returns the linear-strain work, the log-strain work, and
// their absolute difference. The linear work is always the smaller of the two
// for a real reduction, which is the mathematical fact a caller can assert.
func CompareLinearVsLog(sigmaY float64, geo geom.Geometry) (linearW, logW, diff float64, err error) {
	lin, e1 := LinearStrainWork(sigmaY, geo)
	if e1 != nil {
		return flattenCmpErr(0, 0, 0, e1)
	}
	log, e2 := Work(sigmaY, geo)
	if e2 != nil {
		return flattenCmpErr(0, 0, 0, e2)
	}
	return flattenCmpErr(lin, log, log-lin, nil)
}

var (
	errKBelowOne      = &matError{"work multiplier k must be at least 1"}
	errNonPositiveFlow = &matError{"flow rate must be positive"}
	errNonPositiveSpeed = &matError{"wire speed must be positive"}
)
