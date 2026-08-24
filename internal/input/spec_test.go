package input

import (
	"strings"
	"testing"
)

func validSpec() Spec {
	return Spec{
		Material:    "Cu",
		FlowStress:  70,
		DieAngleDeg: 6,
		Mu:          0.05,
		Passes:      []Pass{{EntryDiameter: 2.0, ExitDiameter: 1.6}},
	}
}

func TestValidSpecPasses(t *testing.T) {
	if err := validSpec().Validate(); err != nil {
		t.Errorf("expected valid spec, got %v", err)
	}
}

func TestSpecRejectsZeroFlowStress(t *testing.T) {
	s := validSpec()
	s.FlowStress = 0
	if err := s.Validate(); err == nil {
		t.Errorf("expected error for zero flow stress")
	}
}

func TestSpecRejectsNegativeFriction(t *testing.T) {
	s := validSpec()
	s.Mu = -0.1
	if err := s.Validate(); err == nil {
		t.Errorf("expected error for negative friction")
	}
}

func TestSpecRejectsExitLarger(t *testing.T) {
	s := validSpec()
	s.Passes = []Pass{{EntryDiameter: 1.0, ExitDiameter: 1.2}}
	if err := s.Validate(); err == nil {
		t.Errorf("expected error for exit larger than entry")
	}
}

func TestSpecRejectsEqualDiameters(t *testing.T) {
	s := validSpec()
	s.Passes = []Pass{{EntryDiameter: 1.0, ExitDiameter: 1.0}}
	if err := s.Validate(); err == nil {
		t.Errorf("equal diameters (no reduction) must be rejected")
	}
}

func TestSpecRejectsEmptyPasses(t *testing.T) {
	s := validSpec()
	s.Passes = nil
	if err := s.Validate(); err == nil {
		t.Errorf("expected error for empty passes")
	}
}

func TestFromFileRejectsUnknownField(t *testing.T) {
	// A spec with an unknown field must be rejected because the decoder
	// disallows unknown fields.
	doc := `{"material":"Cu","flow_stress":70,"die_angle_deg":6,"friction":0.05,"passes":[{"entry_diameter":2.0,"exit_diameter":1.6}],"bogus":1}`
	_, err := FromReader(strings.NewReader(doc))
	if err == nil {
		t.Errorf("expected error for unknown field")
	}
}
