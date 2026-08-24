package input

import "testing"

func TestScheduleConnectedSinglePass(t *testing.T) {
	s := validSpec()
	sc, err := NewSchedule(s)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !sc.Connected() {
		t.Errorf("single pass schedule must be connected")
	}
}

func TestScheduleDetectsDisconnect(t *testing.T) {
	s := validSpec()
	s.Passes = []Pass{
		{EntryDiameter: 2.0, ExitDiameter: 1.6},
		{EntryDiameter: 1.4, ExitDiameter: 1.0},
	}
	sc, err := NewSchedule(s)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sc.Connected() {
		t.Errorf("disconnected passes must be reported as not connected")
	}
}

func TestCumulativeExitAndEntry(t *testing.T) {
	s := validSpec()
	s.Passes = []Pass{
		{EntryDiameter: 2.0, ExitDiameter: 1.6},
		{EntryDiameter: 1.6, ExitDiameter: 1.2},
	}
	sc, err := NewSchedule(s)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	entry, _ := sc.CumulativeEntry()
	exit, _ := sc.CumulativeExit()
	if entry != 2.0 || exit != 1.2 {
		t.Errorf("cumulative entry/exit = %v/%v, want 2.0/1.2", entry, exit)
	}
}

func TestDegToRadPositive(t *testing.T) {
	r := DegToRad(180)
	if r <= 3.14159 || r >= 3.1416 {
		t.Errorf("180 deg should be ~pi, got %v", r)
	}
}
