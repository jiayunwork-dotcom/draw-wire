package ideal

import "math"

// Material describes a wire material by its flow (yield) stress and its
// strain-hardening behaviour. A hardening exponent of zero means perfectly
// plastic (constant flow stress).
type Material struct {
	Name       string
	FlowStress float64 // sigma_y0, the reference flow stress
	HardenExp  float64 // n in sigma = sigma_y0 * (1 + eps)^n (n >= 0)
}

// Validate checks that the material constants are physically admissible.
func (m Material) Validate() error {
	if m.FlowStress <= 0 {
		return errFlowStress
	}
	if m.HardenExp < 0 {
		return errHardenExp
	}
	return nil
}

// FlowAt returns the flow stress at a given true strain using a simple
// power-law hardening sigma = sigma_y0 * (1 + eps)^n. With n == 0 the result
// is the constant reference flow stress.
func (m Material) FlowAt(trueStrain float64) (float64, error) {
	if err := m.Validate(); err != nil {
		return 0, err
	}
	if trueStrain < 0 {
		return 0, errNegativeStrain
	}
	return m.FlowStress * math.Pow(1.0+trueStrain, m.HardenExp), nil
}

var (
	errFlowStress   = &matError{"flow stress must be positive"}
	errHardenExp    = &matError{"hardening exponent must not be negative"}
	errNegativeStrain = &matError{"true strain must not be negative"}
)

type matError struct{ msg string }

func (e *matError) Error() string { return e.msg }
