package input

import "testing"

func TestPresetKnown(t *testing.T) {
	p, err := Preset("Cu-ETP")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.FlowStress <= 0 {
		t.Errorf("preset flow stress must be positive, got %v", p.FlowStress)
	}
}

func TestPresetUnknown(t *testing.T) {
	if _, err := Preset("No-Such-Wire"); err == nil {
		t.Errorf("expected error for unknown preset")
	}
}

func TestSpecFromPresetValid(t *testing.T) {
	s, err := SpecFromPreset("Cu-ETP", 2.0, 1.6)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := s.Validate(); err != nil {
		t.Errorf("preset spec must validate: %v", err)
	}
}

func TestSpecFromPresetRejectsInverted(t *testing.T) {
	if _, err := SpecFromPreset("Cu-ETP", 1.0, 2.0); err == nil {
		t.Errorf("expected error for exit larger than entry")
	}
}

func TestListPresetsNonEmpty(t *testing.T) {
	if len(ListPresets()) == 0 {
		t.Errorf("preset list must not be empty")
	}
}
