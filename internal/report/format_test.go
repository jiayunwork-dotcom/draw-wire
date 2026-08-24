package report

import (
	"strings"
	"testing"

	"draw-wire/internal/safety"
)

func sampleTable() Table {
	return Table{
		Material: "Cu",
		Lines: []Line{
			{Pass: 1, Strain: 0.4, SigmaD: 41.5, Ratio: 0.593, Verdict: safety.Safe, Factor: 1.685},
		},
	}
}

func TestRenderTextContainsMaterial(t *testing.T) {
	out := sampleTable().RenderText()
	if !strings.Contains(out, "Cu") {
		t.Errorf("rendered text must contain material name")
	}
	if !strings.Contains(out, "SAFE") {
		t.Errorf("rendered text must contain verdict")
	}
}

func TestToJSONRoundTrip(t *testing.T) {
	raw, err := sampleTable().ToJSON()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(string(raw), "\"sigma_d\"") {
		t.Errorf("json must include sigma_d field")
	}
}

func TestSummaryWorstVerdict(t *testing.T) {
	tbl := sampleTable()
	tbl.Lines = append(tbl.Lines, Line{Pass: 2, SigmaD: 80, Ratio: 80.0 / 70.0, Verdict: safety.Broken})
	if tbl.Summary() != "BREAKS" {
		t.Errorf("summary must report worst verdict BREAKS")
	}
}
