package geom

import (
	"math"
	"testing"
)

func TestCumulativeLogStrainAddsPasses(t *testing.T) {
	p := Pass{
		Geo:      Geometry{EntryDiameter: 1.0, ExitDiameter: 0.5},
		CumEntry: 2.0,
	}
	cum, err := p.CumulativeLogStrain()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := 2.0 * math.Log(2.0/0.5)
	if math.Abs(cum-want) > 1e-9 {
		t.Errorf("cumulative strain = %v, want %v", cum, want)
	}
}

func TestCumulativeEntryMustBePositive(t *testing.T) {
	p := Pass{Geo: Geometry{EntryDiameter: 1.0, ExitDiameter: 0.5}, CumEntry: 0}
	if _, err := p.CumulativeLogStrain(); err == nil {
		t.Errorf("expected error for non-positive cumulative entry")
	}
}
