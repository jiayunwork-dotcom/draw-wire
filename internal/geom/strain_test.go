package geom

import (
	"math"
	"testing"
)

func TestLogStrainPositiveReduction(t *testing.T) {
	g := Geometry{EntryDiameter: 2.0, ExitDiameter: 1.0}
	eps, err := g.LogStrain()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := 2.0 * math.Log(2.0)
	if math.Abs(eps-want) > 1e-9 {
		t.Errorf("epsilon = %v, want %v", eps, want)
	}
}

func TestLogStrainEqualDiametersErrors(t *testing.T) {
	g := Geometry{EntryDiameter: 1.5, ExitDiameter: 1.5}
	if _, err := g.LogStrain(); err == nil {
		t.Errorf("equal diameters are not a valid reduction and must error")
	}
}

func TestValidateRejectsExitNotSmaller(t *testing.T) {
	cases := []Geometry{
		{EntryDiameter: 1.0, ExitDiameter: 1.2},
		{EntryDiameter: 1.0, ExitDiameter: 0.0},
		{EntryDiameter: 0.0, ExitDiameter: 0.5},
	}
	for _, g := range cases {
		if err := g.Validate(); err == nil {
			t.Errorf("expected error for %+v", g)
		}
	}
}

func TestValidateRejectsEqualDiameters(t *testing.T) {
	g := Geometry{EntryDiameter: 1.0, ExitDiameter: 1.0}
	if err := g.Validate(); err == nil {
		t.Errorf("equal diameters are not a valid reduction and must error")
	}
}

func TestLinearStrainUnderestimatesLog(t *testing.T) {
	g := Geometry{EntryDiameter: 2.0, ExitDiameter: 1.2}
	lin, err := g.LinearStrain()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	log, err := g.LogStrain()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if lin >= log {
		t.Errorf("linear strain %v must be below log strain %v", lin, log)
	}
}

func TestAreaReductionRange(t *testing.T) {
	g := Geometry{EntryDiameter: 2.0, ExitDiameter: 1.0}
	r, err := g.AreaReduction()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r <= 0 || r >= 1 {
		t.Errorf("area reduction %v must lie in (0,1)", r)
	}
}
