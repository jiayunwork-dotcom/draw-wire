// Package ideal computes the frictionless homogeneous deformation work of a
// drawing pass. It provides the lower bound against which the Sachs stress
// (which includes friction) is compared, and material flow-stress helpers.
package ideal

import (
	"errors"

	"draw-wire/internal/geom"
)

// Work returns the specific ideal deformation work w = sigma_y * epsilon for a
// pass. This is the energy per unit volume required to reduce the wire in the
// absence of friction and redundant deformation.
func Work(sigmaY float64, geo geom.Geometry) (float64, error) {
	if sigmaY <= 0 {
		return 0, errors.New("flow stress must be positive")
	}
	eps, err := geo.LogStrain()
	if err != nil {
		return 0, err
	}
	return sigmaY * eps, nil
}

// Stress returns the ideal homogeneous drawing stress sigma_d = sigma_y*epsilon,
// the frictionless limit of the Sachs model.
func Stress(sigmaY float64, geo geom.Geometry) (float64, error) {
	return Work(sigmaY, geo)
}

// Efficiency returns the deformation efficiency eta = w_ideal / w_actual, a
// number in (0, 1]: frictionless drawing gives eta == 1, any friction or
// redundant work lowers it. It is purely a reporting quantity.
func Efficiency(sigmaY float64, geo geom.Geometry, actualWork float64) (float64, error) {
	idealW, err := Work(sigmaY, geo)
	if err != nil {
		return 0, err
	}
	if actualWork <= 0 {
		return 0, errors.New("actual work must be positive")
	}
	if idealW <= 0 {
		return 1, nil
	}
	eta := idealW / actualWork
	if eta > 1 {
		eta = 1
	}
	return eta, nil
}
