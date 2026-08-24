package report

import (
	"bytes"
	"strings"
	"testing"

	"draw-wire/internal/safety"
)

func TestWriteCSVContainsHeader(t *testing.T) {
	var buf bytes.Buffer
	tbl := sampleTable()
	if err := tbl.WriteCSV(&buf); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "pass,strain,sigma_d") {
		t.Errorf("csv must include header line")
	}
	if !strings.Contains(out, "SAFE") {
		t.Errorf("csv must include verdict")
	}
}

func TestVerdictFromStringRoundTrip(t *testing.T) {
	for _, s := range []string{"SAFE", "MARGINAL", "BREAKS"} {
		v, err := VerdictFromString(s)
		if err != nil {
			t.Fatalf("unexpected error for %q: %v", s, err)
		}
		if v.String() != s {
			t.Errorf("round trip mismatch: %q -> %v -> %q", s, v, v.String())
		}
	}
	if _, err := VerdictFromString("NOPE"); err == nil {
		t.Errorf("expected error for unknown verdict")
	}
}

func TestHumanParagraphMentionsBreak(t *testing.T) {
	tbl := sampleTable()
	tbl.Lines = append(tbl.Lines, Line{Pass: 2, SigmaD: 80, Ratio: 80.0 / 70.0, Verdict: safety.Broken})
	out := tbl.HumanParagraph()
	if !strings.Contains(out, "break") {
		t.Errorf("human paragraph must mention break when a pass breaks")
	}
}
