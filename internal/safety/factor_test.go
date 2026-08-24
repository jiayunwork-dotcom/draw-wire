package safety

import "testing"

func TestAssessBreaksAtOrAboveYield(t *testing.T) {
	v, err := Assess(70, 70, 0.2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v != Broken {
		t.Errorf("sigma_d >= sigma_y must break, got %v", v)
	}
}

func TestAssessSafeBelowMargin(t *testing.T) {
	v, err := Assess(40, 70, 0.2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v != Safe {
		t.Errorf("sigma_d well below yield must be safe, got %v", v)
	}
}

func TestAssessMarginalInsideBand(t *testing.T) {
	// 0.2 margin => limit 56; 60 is above limit but below 70 -> marginal.
	v, err := Assess(60, 70, 0.2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v != Marginal {
		t.Errorf("sigma_d inside marginal band must be marginal, got %v", v)
	}
}

func TestFactorBelowOneMeansBreak(t *testing.T) {
	f, err := Factor(80, 70)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if f >= 1 {
		t.Errorf("factor %v must be below 1 when sigma_d > sigma_y", f)
	}
}

func TestRatioAtYieldIsOne(t *testing.T) {
	r, err := Ratio(70, 70)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r != 1 {
		t.Errorf("ratio at yield must be 1, got %v", r)
	}
}

func TestAssessScheduleWorstVerdict(t *testing.T) {
	results := []PassResult{
		{Index: 0, SigmaD: 40, SigmaY: 70},
		{Index: 1, SigmaD: 75, SigmaY: 70},
	}
	v, err := AssessSchedule(results, 0.2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v != Broken {
		t.Errorf("any broken pass must make schedule broken, got %v", v)
	}
}
