package report

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"

	"draw-wire/internal/safety"
)

// WriteCSV emits the table as comma-separated values to w. The header line is
// pass,strain,sigma_d,ratio,factor,verdict. It is used by tooling that wants to
// pipe results into a spreadsheet.
func (t Table) WriteCSV(w io.Writer) error {
	cw := csv.NewWriter(w)
	if err := cw.Write([]string{"pass", "strain", "sigma_d", "ratio", "factor", "verdict"}); err != nil {
		return err
	}
	for _, l := range t.Lines {
		row := []string{
			strconv.Itoa(l.Pass),
			fmt.Sprintf("%.6f", l.Strain),
			fmt.Sprintf("%.4f", l.SigmaD),
			fmt.Sprintf("%.6f", l.Ratio),
			fmt.Sprintf("%.4f", l.Factor),
			l.Verdict.String(),
		}
		if err := cw.Write(row); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

// VerdictFromString parses a verdict label back into a Verdict. It is the
// inverse of Verdict.String and is used when reading CSV reports.
func VerdictFromString(s string) (safety.Verdict, error) {
	switch s {
	case "SAFE":
		return safety.Safe, nil
	case "MARGINAL":
		return safety.Marginal, nil
	case "BREAKS":
		return safety.Broken, nil
	default:
		return safety.Broken, fmt.Errorf("unknown verdict %q", s)
	}
}
