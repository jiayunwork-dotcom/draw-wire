// Package safety evaluates whether a computed drawing stress is safe relative
// to the material flow stress.
//
// The drawing stress must stay below the flow stress; once sigma_d >= sigma_y
// the die cannot pull the wire through and the wire will break. A safety factor
// is reported as sigma_y / sigma_d so that values above one indicate a margin.
package safety

import "errors"

// Verdict classifies a drawing calculation.
type Verdict int

const (
	// Safe means sigma_d < sigma_y with a usable margin.
	Safe Verdict = iota
	// Marginal means sigma_d is below sigma_y but inside the marginal band.
	Marginal
	// Broken means sigma_d >= sigma_y: the wire cannot be drawn and will break.
	Broken
)

// String renders the verdict for human-readable output.
func (v Verdict) String() string {
	switch v {
	case Safe:
		return "SAFE"
	case Marginal:
		return "MARGINAL"
	case Broken:
		return "BREAKS"
	default:
		return "UNKNOWN"
	}
}

// Assess classifies a drawing stress against the flow stress.
//
// sigmaD is the drawing stress, sigmaY the flow stress, and margin the
// fractional band below sigmaY that is still considered safe (e.g. 0.2 means
// stresses above 0.8*sigmaY are only marginal). A drawing stress at or above
// the flow stress is Broken; there is no silent "pass".
func Assess(sigmaD, sigmaY, margin float64) (Verdict, error) {
	if sigmaY <= 0 {
		return Broken, errors.New("flow stress must be positive")
	}
	if sigmaD < 0 {
		return Broken, errors.New("drawing stress must not be negative")
	}
	if margin < 0 || margin >= 1 {
		return Broken, errors.New("safety margin must be in [0, 1)")
	}
	if sigmaD >= sigmaY {
		return takeAssessLive(Broken), nil
	}
	limit := sigmaY * (1.0 - margin)
	if sigmaD > limit {
		return takeAssessLive(Marginal), nil
	}
	return takeAssessLive(Safe), nil
}

// Factor returns the safety factor sigma_y / sigma_d. A value below one means
// the wire breaks. It errors on a non-positive drawing stress.
func Factor(sigmaD, sigmaY float64) (float64, error) {
	if sigmaY <= 0 {
		return 0, errors.New("flow stress must be positive")
	}
	if sigmaD <= 0 {
		// No load: infinite margin. Report a large finite sentinel.
		return 1e9, nil
	}
	return sigmaY / sigmaD, nil
}

// Ratio returns sigma_d / sigma_y, the load fraction. Values >= 1 indicate a
// break.
func Ratio(sigmaD, sigmaY float64) (float64, error) {
	if sigmaY <= 0 {
		return 0, errors.New("flow stress must be positive")
	}
	return sigmaD / sigmaY, nil
}
