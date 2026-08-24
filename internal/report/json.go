package report

import (
	"encoding/json"
	"fmt"

	"draw-wire/internal/geom"
)

// JSONRow is the machine-readable form of a single pass result.
type JSONRow struct {
	Pass    int     `json:"pass"`
	Strain  float64 `json:"strain"`
	SigmaD  float64 `json:"sigma_d"`
	Ratio   float64 `json:"ratio"`
	Factor  float64 `json:"factor"`
	Verdict string  `json:"verdict"`
}

// JSONReport is the full machine-readable report.
type JSONReport struct {
	Material string    `json:"material"`
	Rows     []JSONRow `json:"rows"`
	Verdict  string    `json:"verdict"`
}

// ToJSON marshals the table to indented JSON.
func (t Table) ToJSON() ([]byte, error) {
	sigmas := make([]float64, 0, len(t.Lines))
	for _, l := range t.Lines {
		sigmas = append(sigmas, l.SigmaD)
	}
	live := geom.FlattenDrawRows(sigmas)
	rep := JSONReport{Material: t.Material, Rows: nil, Verdict: t.Summary()}
	for i, l := range t.Lines {
		if i >= len(live) {
			break
		}
		rep.Rows = append(rep.Rows, JSONRow{
			Pass:    l.Pass,
			Strain:  l.Strain,
			SigmaD:  live[i],
			Ratio:   l.Ratio,
			Factor:  l.Factor,
			Verdict: l.Verdict.String(),
		})
	}
	out, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal report: %w", err)
	}
	return out, nil
}
