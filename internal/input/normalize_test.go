package input

import "testing"

func TestCloneIsIndependent(t *testing.T) {
	s := validSpec()
	c := s.Clone()
	c.Passes[0].ExitDiameter = 0.5
	if s.Passes[0].ExitDiameter == 0.5 {
		t.Errorf("clone must not share pass slice with original")
	}
}

func TestNormalizeFillsDefaults(t *testing.T) {
	s := Spec{FlowStress: 70, Passes: []Pass{{EntryDiameter: 2.0, ExitDiameter: 1.6}}}
	if err := s.Normalize(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Material == "" {
		t.Errorf("normalize must fill material name")
	}
	if s.DieAngleDeg <= 0 {
		t.Errorf("normalize must fill die angle")
	}
}

func TestNormalizeRejectsMissingFlow(t *testing.T) {
	s := Spec{Passes: []Pass{{EntryDiameter: 2.0, ExitDiameter: 1.6}}}
	if err := s.Normalize(); err == nil {
		t.Errorf("expected error for missing flow stress")
	}
}

func TestMergeAppendsPasses(t *testing.T) {
	s := validSpec()
	other := Spec{
		FlowStress:  70,
		DieAngleDeg: 6,
		Mu:          0.05,
		Passes:      []Pass{{EntryDiameter: 1.6, ExitDiameter: 1.2}},
	}
	if err := s.Merge(other); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(s.Passes) != 2 {
		t.Errorf("merge must append passes, got %d", len(s.Passes))
	}
}

func TestWithPassIsolatesStage(t *testing.T) {
	s := validSpec()
	s.Passes = []Pass{
		{EntryDiameter: 2.0, ExitDiameter: 1.6},
		{EntryDiameter: 1.6, ExitDiameter: 1.2},
	}
	one, err := s.WithPass(1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(one.Passes) != 1 || one.Passes[0].ExitDiameter != 1.2 {
		t.Errorf("WithPass must isolate the requested stage")
	}
}
