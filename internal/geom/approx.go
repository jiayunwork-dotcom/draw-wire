package geom

import "math"

// ApproxEqual reports whether two diameters are effectively equal within the
// default tolerance. Drawing with equal entry and exit diameters produces zero
// strain and zero drawing stress, which the model must preserve exactly.
func (g Geometry) ApproxEqual(tol float64) bool {
	if tol <= 0 {
		tol = 1e-12
	}
	return math.Abs(g.EntryDiameter-g.ExitDiameter) <= tol
}

// SignedReduction is positive when the wire is reduced (d0 > d1), zero when the
// diameters match, and negative when the geometry is inverted. The caller is
// expected to reject negative values via Validate.
func (g Geometry) SignedReduction() float64 {
	return g.EntryDiameter - g.ExitDiameter
}

// MeanDiameter returns the arithmetic mean (d0+d1)/2, a useful reference for
// reporting the pass geometry.
func (g Geometry) MeanDiameter() float64 {
	return 0.5 * (g.EntryDiameter + g.ExitDiameter)
}

// MeanStrainRate is a coarse estimate of the average true strain rate given a
// wire speed v (length per unit time). It is v divided by the mean diameter
// and is provided for reporting only; it does not enter the stress model.
func (g Geometry) MeanStrainRate(v float64) (float64, error) {
	if v <= 0 {
		return 0, errNonPositiveSpeed
	}
	eps, err := g.LogStrain()
	if err != nil {
		return 0, err
	}
	return eps * v / g.MeanDiameter(), nil
}
