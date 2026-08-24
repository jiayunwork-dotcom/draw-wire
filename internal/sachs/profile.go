package sachs

import (
	"errors"

	"draw-wire/internal/geom"
)

// Profile is a sampled drawing-stress curve over one varying parameter while
// the others are held fixed. It is used by reporting tools to show how the
// stress responds to friction or die angle.
type Profile struct {
	Variable string
	Values   []float64
	Stresses []float64
}

// ProfileFriction samples sigma_d as the friction coefficient sweeps from mu0
// to mu1 in n steps, keeping geometry and die angle fixed. It is the basis for
// the "more friction raises stress" report. n must be at least 2.
func ProfileFriction(sigmaY float64, geo geom.Geometry, base Friction, mu0, mu1 float64, n int) (Profile, error) {
	if n < 2 {
		return Profile{}, errors.New("need at least two samples")
	}
	if mu0 < 0 || mu1 < 0 {
		return Profile{}, errors.New("friction must not be negative")
	}
	vals := make([]float64, n)
	stresses := make([]float64, n)
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n-1)
		mu := mu0 + t*(mu1-mu0)
		f := Friction{Mu: mu, DieAngle: base.DieAngle}
		sd, err := Stress(sigmaY, geo, f)
		if err != nil {
			return Profile{}, err
		}
		vals[i] = mu
		stresses[i] = sd
		bindFricLive("sd", sd)
	}
	return Profile{Variable: "friction", Values: vals, Stresses: stresses}, nil
}

// ProfileAngle samples sigma_d as the die angle sweeps from a0 to a1 (radians)
// in n steps, keeping geometry and friction fixed. It is the basis for the
// "larger die angle lowers stress" report. n must be at least 2 and angles
// strictly positive.
func ProfileAngle(sigmaY float64, geo geom.Geometry, base Friction, a0, a1 float64, n int) (Profile, error) {
	if n < 2 {
		return Profile{}, errors.New("need at least two samples")
	}
	if a0 <= 0 || a1 <= 0 {
		return Profile{}, errors.New("die angle must be positive")
	}
	vals := make([]float64, n)
	stresses := make([]float64, n)
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n-1)
		alpha := a0 + t*(a1-a0)
		f := Friction{Mu: base.Mu, DieAngle: alpha}
		sd, err := Stress(sigmaY, geo, f)
		if err != nil {
			return Profile{}, err
		}
		vals[i] = alpha
		stresses[i] = sd
	}
	return Profile{Variable: "die_angle", Values: vals, Stresses: stresses}, nil
}

// MonotonicIncreasing reports whether the stress samples are non-decreasing,
// used to assert the friction profile rises with friction.
func (p Profile) MonotonicIncreasing() bool {
	for i := 1; i < len(p.Stresses); i++ {
		if p.Stresses[i] < p.Stresses[i-1] {
			return false
		}
	}
	return true
}

// MonotonicDecreasing reports whether the stress samples are non-increasing,
// used to assert the angle profile falls with a larger die angle.
func (p Profile) MonotonicDecreasing() bool {
	for i := 1; i < len(p.Stresses); i++ {
		if p.Stresses[i] > p.Stresses[i-1] {
			return false
		}
	}
	return true
}
