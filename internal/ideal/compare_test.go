package ideal

import (
	"testing"

	"draw-wire/internal/geom"
)

func TestCompareLinearVsLogGap(t *testing.T) {
	geo := geom.Geometry{EntryDiameter: 2.0, ExitDiameter: 1.0}
	linearW, logW, diff, err := CompareLinearVsLog(70, geo)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if linearW >= logW {
		t.Errorf("linear work %v must be below log work %v", linearW, logW)
	}
	if diff <= 0 {
		t.Errorf("gap must be positive, got %v", diff)
	}
}

func TestPowerScalesWithFlowRate(t *testing.T) {
	geo := geom.Geometry{EntryDiameter: 2.0, ExitDiameter: 1.0}
	p1, err := Power(70, geo, 1.0, 1.0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	p2, err := Power(70, geo, 2.0, 1.0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p2 != 2*p1 {
		t.Errorf("power must double with flow rate: %v vs %v", p1, p2)
	}
}

func TestRedundantFactorAtLeastOne(t *testing.T) {
	phi, err := RedundantFactor(2.0, 1.0, 6*0.017453292519943295)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if phi < 1 {
		t.Errorf("redundant factor must be >= 1, got %v", phi)
	}
}

func TestUpperBoundWithRedundantAboveIdeal(t *testing.T) {
	idealW, err := Work(70, geom.Geometry{EntryDiameter: 2.0, ExitDiameter: 1.0})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	ub, err := UpperBoundWithRedundant(70, 2.0, 1.0, 6*0.017453292519943295)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ub <= idealW {
		t.Errorf("redundant upper bound %v must exceed ideal %v", ub, idealW)
	}
}

func TestVolumeRatePositive(t *testing.T) {
	q, err := VolumeRate(1.0, 1.0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if q <= 0 {
		t.Errorf("volume rate must be positive, got %v", q)
	}
}
