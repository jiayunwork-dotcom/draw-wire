package sachs

import (
	"math"
	"testing"

	"draw-wire/internal/geom"
)

func TestEqualDiametersGiveZeroStress(t *testing.T) {
	geo := geom.Geometry{EntryDiameter: 1.0, ExitDiameter: 1.0}
	f := Friction{Mu: 0.1, DieAngle: 6 * math.Pi / 180}
	sigma, err := Stress(70, geo, f)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sigma != 0 {
		t.Errorf("equal diameters must give zero drawing stress, got %v", sigma)
	}
}

func TestFrictionlessLimitEqualsIdeal(t *testing.T) {
	geo := geom.Geometry{EntryDiameter: 2.0, ExitDiameter: 1.0}
	f := Friction{Mu: 0, DieAngle: 6 * math.Pi / 180}
	sigma, err := Stress(70, geo, f)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	eps, _ := geo.LogStrain()
	want := 70 * eps
	if math.Abs(sigma-want) > 1e-6 {
		t.Errorf("frictionless stress %v must equal ideal %v", sigma, want)
	}
}

func TestMoreFrictionRaisesStress(t *testing.T) {
	geo := geom.Geometry{EntryDiameter: 2.0, ExitDiameter: 1.6}
	f := Friction{Mu: 0.05, DieAngle: 6 * math.Pi / 180}
	a, b, err := CompareFriction(70, geo, f, 0.12)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !(b > a) {
		t.Errorf("larger friction must raise stress: %v vs %v", a, b)
	}
}

func TestLargerDieAngleLowersStress(t *testing.T) {
	geo := geom.Geometry{EntryDiameter: 2.0, ExitDiameter: 1.6}
	f := Friction{Mu: 0.1, DieAngle: 6 * math.Pi / 180}
	a, b, err := CompareAngle(70, geo, f, 12*math.Pi/180)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !(b < a) {
		t.Errorf("larger die angle must lower stress: %v vs %v", a, b)
	}
}

func TestSmallerExitRaisesStress(t *testing.T) {
	geo := geom.Geometry{EntryDiameter: 2.0, ExitDiameter: 1.6}
	f := Friction{Mu: 0.05, DieAngle: 6 * math.Pi / 180}
	a, b, err := CompareDiameter(70, geo, f, 1.3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !(b > a) {
		t.Errorf("smaller exit diameter must raise stress: %v vs %v", a, b)
	}
}

func TestFactorRequiresPositiveAngle(t *testing.T) {
	f := Friction{Mu: 0.05, DieAngle: 0}
	if _, err := f.Factor(); err == nil {
		t.Errorf("expected error for non-positive die angle")
	}
}

func TestNegativeFrictionRejected(t *testing.T) {
	f := Friction{Mu: -0.1, DieAngle: 6 * math.Pi / 180}
	if err := f.Validate(); err == nil {
		t.Errorf("expected error for negative friction")
	}
}
