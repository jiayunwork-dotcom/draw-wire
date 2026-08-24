package ideal

import (
	"errors"
	"math"
)

// RedundantFactor estimates the redundant-work factor phi used in the
// inhomogeneous upper-bound drawing stress sigma_d = phi * sigma_y * epsilon.
//
// For round-wire drawing a common approximation is phi = 1 + (1/sqrt(3))*(a/L),
// where a is the wire radius at the die exit and L the contact-length
// projection L = (d0 - d1)/(2 sin alpha). The factor grows as the die angle
// shrinks (longer contact) and as the reduction per pass shrinks (thicker wire
// relative to reduction). It is always >= 1.
func RedundantFactor(entryDiameter, exitDiameter, dieAngleRad float64) (float64, error) {
	if entryDiameter <= 0 || exitDiameter <= 0 || exitDiameter >= entryDiameter {
		return 0, errors.New("invalid diameters for redundant factor")
	}
	if dieAngleRad <= 0 {
		return 0, errors.New("die angle must be positive")
	}
	a := 0.5 * exitDiameter
	d0 := entryDiameter
	d1 := exitDiameter
	L := (d0 - d1) / (2.0 * math.Sin(dieAngleRad))
	if L <= 0 {
		return 0, errors.New("contact length must be positive")
	}
	ratio := a / L
	return 1.0 + ratio/math.Sqrt(3.0), nil
}

// UpperBoundWithRedundant returns the inhomogeneous upper-bound stress
// sigma_d = phi * sigma_y * epsilon, combining the redundant factor with the
// ideal homogeneous stress. It is reported alongside the Sachs stress so a user
// can see the redundant-deformation contribution separately from friction.
func UpperBoundWithRedundant(sigmaY, entryDiameter, exitDiameter, dieAngleRad float64) (float64, error) {
	if sigmaY <= 0 {
		return 0, errors.New("flow stress must be positive")
	}
	phi, err := RedundantFactor(entryDiameter, exitDiameter, dieAngleRad)
	if err != nil {
		return 0, err
	}
	eps := 2.0 * math.Log(entryDiameter/exitDiameter)
	return phi * sigmaY * eps, nil
}

// ContactLength returns the projected die-contact length L of a pass.
func ContactLength(entryDiameter, exitDiameter, dieAngleRad float64) (float64, error) {
	if entryDiameter <= 0 || exitDiameter <= 0 || exitDiameter >= entryDiameter {
		return 0, errors.New("invalid diameters for contact length")
	}
	if dieAngleRad <= 0 {
		return 0, errors.New("die angle must be positive")
	}
	return (entryDiameter - exitDiameter) / (2.0 * math.Sin(dieAngleRad)), nil
}
