package sachs

import (
	"math"
	"testing"

	"draw-wire/internal/geom"
)

func TestBreakLimitBelowYieldStress(t *testing.T) {
	geo := geom.Geometry{EntryDiameter: 2.0, ExitDiameter: 1.9}
	b, err := BreakLimit(70, geo, 1e-6)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	f := Friction{Mu: b * math.Tan(1.0), DieAngle: 1.0}
	s, err := Stress(70, geo, f)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(s-70) > 1e-2 {
		t.Errorf("break limit should give sigma_d == 70, got %v", s)
	}
}

func TestBreakLimitGeometryAlreadyBreaks(t *testing.T) {
	// d0=2, d1=1 gives a large reduction whose even frictionless stress exceeds
	// the flow stress, so no friction budget exists.
	geo := geom.Geometry{EntryDiameter: 2.0, ExitDiameter: 1.0}
	if _, err := BreakLimit(70, geo, 1e-6); err == nil {
		t.Errorf("expected error when geometry alone breaks")
	}
}

func TestFrictionlessLimitMatchesIdeal(t *testing.T) {
	geo := geom.Geometry{EntryDiameter: 2.0, ExitDiameter: 1.0}
	lim, err := FrictionlessLimit(70, geo)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	eps, _ := geo.LogStrain()
	if math.Abs(lim-70*eps) > 1e-9 {
		t.Errorf("frictionless limit %v must equal ideal %v", lim, 70*eps)
	}
}

func TestRelativePenaltyPositive(t *testing.T) {
	geo := geom.Geometry{EntryDiameter: 2.0, ExitDiameter: 1.6}
	f := Friction{Mu: 0.1, DieAngle: 6 * math.Pi / 180}
	p, err := RelativeFrictionPenalty(70, geo, f)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p <= 0 {
		t.Errorf("friction penalty must be positive, got %v", p)
	}
}

func TestProfileFrictionIncreases(t *testing.T) {
	geo := geom.Geometry{EntryDiameter: 2.0, ExitDiameter: 1.6}
	base := Friction{Mu: 0.05, DieAngle: 6 * math.Pi / 180}
	p, err := ProfileFriction(70, geo, base, 0.0, 0.2, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !p.MonotonicIncreasing() {
		t.Errorf("friction profile must be non-decreasing")
	}
}

func TestProfileAngleDecreases(t *testing.T) {
	geo := geom.Geometry{EntryDiameter: 2.0, ExitDiameter: 1.6}
	base := Friction{Mu: 0.1, DieAngle: 6 * math.Pi / 180}
	p, err := ProfileAngle(70, geo, base, 3*math.Pi/180, 15*math.Pi/180, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !p.MonotonicDecreasing() {
		t.Errorf("die-angle profile must be non-increasing")
	}
}

func TestSeriesWorstFactor(t *testing.T) {
	passes := []geom.Geometry{
		{EntryDiameter: 2.0, ExitDiameter: 1.6},
		{EntryDiameter: 1.6, ExitDiameter: 1.0},
	}
	f := Friction{Mu: 0.05, DieAngle: 6 * math.Pi / 180}
	res, err := Series(70, passes, f)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res) != 2 {
		t.Fatalf("expected 2 results, got %d", len(res))
	}
	w, err := WorstFactor(res)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if w <= 0 {
		t.Errorf("worst factor must be positive, got %v", w)
	}
}
