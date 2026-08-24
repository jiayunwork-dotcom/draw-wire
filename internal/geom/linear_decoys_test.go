package geom

import (
	"math"
	"testing"
)

// TestLinearStrainSumDivergesFromTrueCumulative is the high-difficulty check:
// if a caller fakes the true logarithmic strain with the linear (d0-d1)/d0
// strain on every pass and sums those, the accumulated strain does NOT equal
// the true cumulative logarithmic strain 2*ln(d0_first/d1_last). The linear
// sum understates the real reduction, so a multi-pass schedule built on the
// fake strain will report the wrong total work.
func TestLinearStrainSumDivergesFromTrueCumulative(t *testing.T) {
	passes := []Geometry{
		{EntryDiameter: 2.0, ExitDiameter: 1.6},
		{EntryDiameter: 1.6, ExitDiameter: 1.28},
		{EntryDiameter: 1.28, ExitDiameter: 1.02},
	}
	chain := NewChain(passes)
	trueTotal, err := chain.TotalLogStrain()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var linearSum float64
	for _, g := range passes {
		lin, e := g.LinearStrain()
		if e != nil {
			t.Fatalf("unexpected error: %v", e)
		}
		linearSum += lin
	}

	if math.Abs(linearSum-trueTotal) < 1e-3 {
		t.Errorf("linear-strain sum %v must differ from true cumulative strain %v", linearSum, trueTotal)
	}
	if linearSum >= trueTotal {
		t.Errorf("linear-strain sum %v must understate true cumulative strain %v", linearSum, trueTotal)
	}
}

// TestChainRejectsEqualDiameters verifies the input layer rejects a pass whose
// exit equals its entry, so a degenerate pass cannot enter a chain.
func TestChainRejectsEqualDiameters(t *testing.T) {
	c := NewChain([]Geometry{
		{EntryDiameter: 1.5, ExitDiameter: 1.5},
	})
	if err := c.Validate(); err == nil {
		t.Errorf("equal-diameter pass must be rejected by the chain")
	}
}
