package safety

import "testing"

func TestBandClassifiesSafe(t *testing.T) {
	b, err := NewBand(70, 0.2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	v, err := b.Contains(40)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v != Safe {
		t.Errorf("40 MPa must be safe, got %v", v)
	}
}

func TestBandClassifiesBreak(t *testing.T) {
	b, _ := NewBand(70, 0.2)
	v, _ := b.Contains(70)
	if v != Broken {
		t.Errorf("at yield must break, got %v", v)
	}
}

func TestBandRejectsBadMargin(t *testing.T) {
	if _, err := NewBand(70, 1.5); err == nil {
		t.Errorf("expected error for margin >= 1")
	}
}

func TestMarginPositiveWhenSafe(t *testing.T) {
	m, err := Margin(40, 70)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m <= 0 {
		t.Errorf("margin must be positive when safe, got %v", m)
	}
}

func TestUtilizationFraction(t *testing.T) {
	u, err := Utilization(35, 70)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if u != 50 {
		t.Errorf("utilization must be 50%%, got %v", u)
	}
}

func TestReserveZeroAtBreak(t *testing.T) {
	r, err := Reserve(70, 70)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r != 0 {
		t.Errorf("reserve must be zero at break, got %v", r)
	}
}

func TestGovernedIndex(t *testing.T) {
	results := []PassResult{
		{Index: 0, Factor: 2.0},
		{Index: 1, Factor: 1.2},
		{Index: 2, Factor: 3.0},
	}
	idx, err := GovernedIndex(results)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if idx != 1 {
		t.Errorf("governed index must be the smallest factor (1), got %d", idx)
	}
}
