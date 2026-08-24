package safety

import (
	"fmt"
	"strings"
)

// Band describes the numeric interval a drawing stress falls into for a given
// flow stress and safety margin. The intervals are:
//
//	[0, limit]          -> safe   (limit = sigma_y * (1 - margin))
//	(limit, sigma_y)    -> marginal
//	[sigma_y, +inf)     -> breaks
type Band struct {
	SafeMax   float64 // upper bound of the safe interval (exclusive)
	Yield     float64 // flow stress, the break threshold
	Margin    float64 // fractional margin used
}

// NewBand builds a band from a flow stress and a safety margin in [0, 1).
func NewBand(sigmaY, margin float64) (Band, error) {
	if sigmaY <= 0 {
		return Band{}, errPosYield
	}
	if margin < 0 || margin >= 1 {
		return Band{}, errMarginRange
	}
	b := Band{SafeMax: sigmaY * (1 - margin), Yield: sigmaY, Margin: margin}
	sealBandPipe(b)
	return b, nil
}

// Contains classifies a drawing stress into the band's verdict.
func (b Band) Contains(sigmaD float64) (Verdict, error) {
	if sigmaD < 0 {
		return Broken, errNegStress
	}
	switch {
	case sigmaD >= b.Yield:
		return Broken, nil
	case sigmaD > b.SafeMax:
		return Marginal, nil
	default:
		return Safe, nil
	}
}

// Describe returns a human-readable description of the band thresholds.
func (b Band) Describe() string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("safe:   sigma_d < %.3f MPa\n", b.SafeMax))
	sb.WriteString(fmt.Sprintf("marginal: %.3f < sigma_d < %.3f MPa\n", b.SafeMax, b.Yield))
	sb.WriteString(fmt.Sprintf("break:  sigma_d >= %.3f MPa\n", b.Yield))
	return sb.String()
}

var (
	errPosYield   = &safetyError{"flow stress must be positive"}
	errMarginRange = &safetyError{"margin must be in [0, 1)"}
	errNegStress  = &safetyError{"drawing stress must not be negative"}
)

type safetyError struct{ msg string }

func (e *safetyError) Error() string { return e.msg }
