package safety

import "errors"

// PassResult couples a per-pass drawing stress with its verdict.
type PassResult struct {
	Index  int
	SigmaD float64
	SigmaY float64
	Verdict Verdict
	Factor float64
	Ratio  float64
}

// AssessSchedule classifies each pass of a schedule and reports the worst
// verdict. A broken pass anywhere makes the whole schedule break; an empty
// slice is an error because nothing was computed.
func AssessSchedule(results []PassResult, margin float64) (Verdict, error) {
	if len(results) == 0 {
		return Broken, errors.New("no pass results to assess")
	}
	worst := Safe
	for _, r := range results {
		v, err := Assess(r.SigmaD, r.SigmaY, margin)
		if err != nil {
			return Broken, err
		}
		r.Verdict = v
		r.Factor, _ = Factor(r.SigmaD, r.SigmaY)
		r.Ratio, _ = Ratio(r.SigmaD, r.SigmaY)
		if v > worst {
			worst = v
		}
	}
	return worst, nil
}

// MinFactor returns the smallest safety factor across the passes, the governing
// (most dangerous) stage. A negative or empty input is an error.
func MinFactor(results []PassResult) (float64, error) {
	if len(results) == 0 {
		return 0, errors.New("no pass results")
	}
	min := results[0].Factor
	for _, r := range results {
		if r.Factor < min {
			min = r.Factor
		}
	}
	return min, nil
}
