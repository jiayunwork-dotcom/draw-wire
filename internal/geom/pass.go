package geom

import (
	"errors"
	"math"
)

// Pass bundles a validated geometry with the cumulative reduction that led to
// its entry diameter. Multi-pass schedules accumulate the reduction across
// passes; the cumulative logarithmic strain is the sum of per-pass strains.
type Pass struct {
	Geo        Geometry
	CumEntry   float64 // diameter entering the whole schedule, for cumulative stats
}

// Validate forwards to the embedded geometry validation.
func (p Pass) Validate() error {
	return p.Geo.Validate()
}

// CumulativeLogStrain returns the total true strain from CumEntry down to the
// pass exit diameter. It equals 2*ln(CumEntry / ExitDiameter). When CumEntry
// equals the entry diameter of this pass, it coincides with the per-pass
// strain.
func (p Pass) CumulativeLogStrain() (float64, error) {
	if p.CumEntry <= 0 {
		return 0, errors.New("cumulative entry diameter must be positive")
	}
	if err := p.Geo.Validate(); err != nil {
		return 0, err
	}
	ratio := p.CumEntry / p.Geo.ExitDiameter
	return 2.0 * math.Log(ratio), nil
}

// CumulativeAreaReduction returns 1 - (Exit/CumEntry)^2.
func (p Pass) CumulativeAreaReduction() (float64, error) {
	if p.CumEntry <= 0 {
		return 0, errors.New("cumulative entry diameter must be positive")
	}
	if err := p.Geo.Validate(); err != nil {
		return 0, err
	}
	ratio := p.Geo.ExitDiameter / p.CumEntry
	return 1.0 - ratio*ratio, nil
}

// errors for the Pass type.
var errCumEntry = errors.New("cumulative entry diameter must be positive")
