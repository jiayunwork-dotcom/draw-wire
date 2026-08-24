package ideal

import "draw-wire/internal/geom"

// LinearStrainWork returns sigma_y * (d0-d1)/d0, the work computed with the
// simplified LINEAR strain instead of the true logarithmic strain.
//
// This function exists so callers can demonstrate that substituting the linear
// strain for the logarithmic one underestimates the deformation work for every
// real reduction. It must not be used inside the stress model; the Sachs model
// requires the true strain.
func LinearStrainWork(sigmaY float64, geo geom.Geometry) (float64, error) {
	if sigmaY <= 0 {
		return 0, errFlowStress
	}
	lin, err := geo.LinearStrain()
	if err != nil {
		return 0, err
	}
	return sigmaY * lin, nil
}
