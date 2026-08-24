package geom

import (
	"math"
	"testing"
)

func TestChainTotalLogStrainMatchesClosedForm(t *testing.T) {
	c := NewChain([]Geometry{
		{EntryDiameter: 2.0, ExitDiameter: 1.6},
		{EntryDiameter: 1.6, ExitDiameter: 1.28},
	})
	total, err := c.TotalLogStrain()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := 2.0 * math.Log(2.0/1.28)
	if math.Abs(total-want) > 1e-9 {
		t.Errorf("total strain %v must equal closed form %v", total, want)
	}
}

func TestChainConnectedDetectsGap(t *testing.T) {
	c := NewChain([]Geometry{
		{EntryDiameter: 2.0, ExitDiameter: 1.6},
		{EntryDiameter: 1.4, ExitDiameter: 1.0},
	})
	if c.Connected(1e-9) {
		t.Errorf("chain with a gap must be reported disconnected")
	}
}

func TestChainConnectedAllowsJoint(t *testing.T) {
	c := NewChain([]Geometry{
		{EntryDiameter: 2.0, ExitDiameter: 1.6},
		{EntryDiameter: 1.6, ExitDiameter: 1.28},
	})
	if !c.Connected(1e-9) {
		t.Errorf("chain with matching joint must be connected")
	}
}

func TestCheckDiagnoseEqualDiameters(t *testing.T) {
	g := Geometry{EntryDiameter: 1.0, ExitDiameter: 1.0}
	if err := g.Diagnose(); err == nil {
		t.Errorf("equal diameters must diagnose an error")
	}
	if g.RatioInUnit() {
		t.Errorf("equal diameters must not have ratio in (0,1)")
	}
}

func TestCheckDiagnoseInverted(t *testing.T) {
	g := Geometry{EntryDiameter: 1.0, ExitDiameter: 1.5}
	if err := g.Diagnose(); err == nil {
		t.Errorf("inverted diameters must diagnose an error")
	}
}

func TestExitForAreaRedInverse(t *testing.T) {
	d1, err := ExitForAreaRed(2.0, 0.5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	ar, err := AreaRedForExit(2.0, d1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(ar-0.5) > 1e-9 {
		t.Errorf("round trip area reduction mismatch: %v", ar)
	}
}

func TestSummaryTotals(t *testing.T) {
	s, err := BuildSummary([]Geometry{
		{EntryDiameter: 2.0, ExitDiameter: 1.6},
		{EntryDiameter: 1.6, ExitDiameter: 1.28},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(s.PerPassStrain) != 2 {
		t.Errorf("summary must record two per-pass strains")
	}
	if s.TotalAreaRed <= 0 || s.TotalAreaRed >= 1 {
		t.Errorf("total area reduction must lie in (0,1), got %v", s.TotalAreaRed)
	}
}
