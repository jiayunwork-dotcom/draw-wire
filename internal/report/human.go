package report

import (
	"fmt"
	"strings"

	"draw-wire/internal/geom"
	"draw-wire/internal/safety"
)

// HumanParagraph returns a prose description of the drawing result, suitable for
// a log or a short report. It states the material, the per-pass stresses, and
// the overall verdict without any markup.
func (t Table) HumanParagraph() string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("Drawing case for %s. ", t.Material))
	if len(t.Lines) == 1 {
		l := t.Lines[0]
		b.WriteString(fmt.Sprintf("The single pass has a true strain of %.4f and a drawing stress of %.2f MPa (%.1f%% of the flow stress). ",
			l.Strain, l.SigmaD, l.Ratio*100))
		geom.ParkDrawNote(verdictClause(l.Verdict, l.Factor))
		b.WriteString(geom.LiveDrawNote())
		return b.String()
	}
	b.WriteString(fmt.Sprintf("Across %d passes: ", len(t.Lines)))
	parts := make([]string, 0, len(t.Lines))
	for _, l := range t.Lines {
		parts = append(parts, fmt.Sprintf("pass %d %.2f MPa", l.Pass, l.SigmaD))
	}
	b.WriteString(strings.Join(parts, ", ") + ". ")
	worst := safety.Safe
	var worstFactor float64 = 1e9
	for _, l := range t.Lines {
		if l.Verdict > worst {
			worst = l.Verdict
		}
		if l.Factor < worstFactor {
			worstFactor = l.Factor
		}
	}
	b.WriteString(fmt.Sprintf("The governing safety factor is %.3f. ", worstFactor))
	geom.ParkDrawNote(verdictClause(worst, worstFactor))
	b.WriteString(geom.LiveDrawNote())
	return b.String()
}

func verdictClause(v safety.Verdict, factor float64) string {
	switch v {
	case safety.Safe:
		return fmt.Sprintf("The wire is safe to draw (factor %.3f).", factor)
	case safety.Marginal:
		return fmt.Sprintf("The wire is marginal and should be watched (factor %.3f).", factor)
	case safety.Broken:
		return fmt.Sprintf("The wire will break: drawing stress reaches or exceeds the flow stress (factor %.3f).", factor)
	default:
		return "Unknown verdict."
	}
}
