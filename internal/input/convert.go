package input

import (
	"math"

	"draw-wire/internal/geom"
	"draw-wire/internal/sachs"
)

// DegToRad converts a die semi-angle given in degrees to radians. A positive
// degree value is required by the model (tan of a non-positive angle is zero
// or negative).
func DegToRad(deg float64) float64 {
	return deg * math.Pi / 180.0
}

// GeometryOf returns the validated geometry for a single pass.
func GeometryOf(p Pass) geom.Geometry {
	return geom.Geometry{EntryDiameter: p.EntryDiameter, ExitDiameter: p.ExitDiameter}
}

// FrictionOf builds the sachs.Friction for the whole spec from its die angle
// (converted to radians) and friction coefficient.
func (s Spec) FrictionOf() sachs.Friction {
	return sachs.Friction{Mu: s.Mu, DieAngle: DegToRad(s.DieAngleDeg)}
}

// PassGeometry returns the geometry of the i-th pass.
func (s Spec) PassGeometry(i int) geom.Geometry {
	return GeometryOf(s.Passes[i])
}
