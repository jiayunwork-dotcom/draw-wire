package ideal

import (
	"math"
	"testing"

	"draw-wire/internal/geom"
)

func TestWorkEqualsSigmaYTimesStrain(t *testing.T) {
	geo := geom.Geometry{EntryDiameter: 2.0, ExitDiameter: 1.0}
	w, err := Work(70, geo)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	eps, _ := geo.LogStrain()
	want := 70 * eps
	if math.Abs(w-want) > 1e-9 {
		t.Errorf("work = %v, want %v", w, want)
	}
}

func TestLinearWorkBelowLogWork(t *testing.T) {
	geo := geom.Geometry{EntryDiameter: 2.0, ExitDiameter: 1.2}
	logW, err := Work(70, geo)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	linW, err := LinearStrainWork(70, geo)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if linW >= logW {
		t.Errorf("linear-strain work %v must be below log-strain work %v", linW, logW)
	}
}

func TestMaterialHardeningRaisesFlow(t *testing.T) {
	m := Material{Name: "Cu", FlowStress: 70, HardenExp: 0.3}
	low, err := m.FlowAt(0.1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	high, err := m.FlowAt(0.5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !(high > low) {
		t.Errorf("hardening must raise flow stress: %v vs %v", low, high)
	}
}

func TestEfficiencyWithinUnit(t *testing.T) {
	geo := geom.Geometry{EntryDiameter: 2.0, ExitDiameter: 1.0}
	idealW, _ := Work(70, geo)
	eta, err := Efficiency(70, geo, idealW*1.4)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if eta <= 0 || eta > 1 {
		t.Errorf("efficiency %v must lie in (0,1]", eta)
	}
}
