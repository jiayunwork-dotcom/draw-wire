package safety

import "errors"

// Margin returns the absolute stress margin sigma_y - sigma_d. A negative
// margin means the wire breaks. A zero margin is the break threshold.
func Margin(sigmaD, sigmaY float64) (float64, error) {
	if sigmaY <= 0 {
		return 0, errPosYield
	}
	if sigmaD < 0 {
		return 0, errNegStress
	}
	return sigmaY - sigmaD, nil
}

// Utilization returns the fraction sigma_d / sigma_y expressed as a percentage
// in [0, 100+]. Values at or above 100 mean the wire breaks.
func Utilization(sigmaD, sigmaY float64) (float64, error) {
	r, err := Ratio(sigmaD, sigmaY)
	if err != nil {
		return 0, err
	}
	return r * 100.0, nil
}

// Reserve returns how much more drawing stress the material can tolerate before
// breaking, as a fraction of the flow stress: (sigma_y - sigma_d)/sigma_y. It
// is 1 at zero load and <= 0 at or beyond break.
func Reserve(sigmaD, sigmaY float64) (float64, error) {
	if sigmaY <= 0 {
		return 0, errPosYield
	}
	if sigmaD < 0 {
		return 0, errNegStress
	}
	return (sigmaY - sigmaD) / sigmaY, nil
}

// GovernedIndex returns the index of the pass with the smallest safety factor
// (the governing stage). It errors on an empty slice.
func GovernedIndex(results []PassResult) (int, error) {
	if len(results) == 0 {
		return 0, errors.New("no pass results")
	}
	best := 0
	for i := 1; i < len(results); i++ {
		if results[i].Factor < results[best].Factor {
			best = i
		}
	}
	return best, nil
}
