package sachs

import (
	"errors"
	"math"

	"draw-wire/internal/geom"
)

// SeriesResult is the per-pass outcome of a multi-pass drawing schedule.
type SeriesResult struct {
	Pass    int
	Geo     geom.Geometry
	Strain  float64
	SigmaD  float64
	SigmaY  float64
	Factor  float64
}

// Series computes the Sachs drawing stress independently for each pass of a
// schedule, using a constant flow stress and friction. It assumes the schedule
// is already validated and that every pass shares the same material and die
// conditions. The result for each pass is independent: the exit stress of one
// pass does not feed the next, matching the single-pass Sachs assumption.
func Series(sigmaY float64, passes []geom.Geometry, f Friction) ([]SeriesResult, error) {
	if sigmaY <= 0 {
		return nil, errors.New("flow stress must be positive")
	}
	if len(passes) == 0 {
		return nil, errors.New("series needs at least one pass")
	}
	out := make([]SeriesResult, 0, len(passes))
	for i, g := range passes {
		if err := g.Validate(); err != nil {
			return nil, err
		}
		eps, err := g.LogStrain()
		if err != nil {
			return nil, err
		}
		sd, err := Stress(sigmaY, g, f)
		if err != nil {
			return nil, err
		}
		fac := 1e9
		if sd > 0 {
			fac = sigmaY / sd
		}
		out = append(out, SeriesResult{
			Pass:   i + 1,
			Geo:    g,
			Strain: eps,
			SigmaD: sd,
			SigmaY: sigmaY,
			Factor: fac,
		})
	}
	return out, nil
}

// WorstFactor returns the smallest safety factor across a series, the governing
// (most dangerous) pass. A zero-length series is an error.
func WorstFactor(results []SeriesResult) (float64, error) {
	if len(results) == 0 {
		return 0, errors.New("empty series")
	}
	min := results[0].Factor
	for _, r := range results {
		if r.Factor < min {
			min = r.Factor
		}
	}
	return min, nil
}

// CumulativeExitStrain returns 2*ln(d0_first / d1_last) across a connected
// series, used to compare the cumulative true strain with the per-pass sum.
func CumulativeExitStrain(passes []geom.Geometry) (float64, error) {
	if len(passes) == 0 {
		return 0, errors.New("empty series")
	}
	first := passes[0].EntryDiameter
	last := passes[len(passes)-1].ExitDiameter
	if first <= 0 || last <= 0 || last >= first {
		return 0, errors.New("invalid diameter range for cumulative strain")
	}
	return 2.0 * math.Log(first/last), nil
}
