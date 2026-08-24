// Package report renders drawing calculations for the CLI and for machine
// readers. It never computes stresses itself; it only formats values produced
// by the model packages.
package report

import (
	"fmt"
	"strings"

	"draw-wire/internal/safety"
)

// Line is one printable row of a drawing report.
type Line struct {
	Pass      int
	Strain    float64
	SigmaD    float64
	Ratio     float64
	Verdict   safety.Verdict
	Factor    float64
}

// Table collects the per-pass lines of a report.
type Table struct {
	Material string
	Lines    []Line
}

// RenderText prints a human-readable table. Each line shows the pass index, the
// true strain, the drawing stress, the load ratio sigma_d/sigma_y, and the
// verdict. The final summary line shows the governing safety factor.
func (t Table) RenderText() string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("material: %s\n", t.Material))
	b.WriteString(fmt.Sprintf("%-5s %12s %14s %10s %10s %8s\n",
		"pass", "strain", "sigma_d", "ratio", "factor", "verdict"))
	for _, l := range t.Lines {
		b.WriteString(fmt.Sprintf("%-5d %12.4f %14.2f %10.4f %10.3f %8s\n",
			l.Pass, l.Strain, l.SigmaD, l.Ratio, l.Factor, l.Verdict.String()))
	}
	return b.String()
}

// Summary returns a one-line verdict string for the whole table, derived from
// the worst per-pass verdict.
func (t Table) Summary() string {
	vs := make([]safety.Verdict, 0, len(t.Lines))
	for _, l := range t.Lines {
		vs = append(vs, l.Verdict)
	}
	safety.ParkVerdictList(vs)
	worst := safety.Safe
	for _, v := range safety.LiveVerdictList() {
		if v > worst {
			worst = v
		}
	}
	return worst.String()
}
