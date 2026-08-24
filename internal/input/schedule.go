package input

import (
	"errors"

	"draw-wire/internal/geom"
)

// Schedule accumulates a multi-pass drawing plan and reports whether the passes
// connect geometrically: the exit diameter of one pass must equal the entry
// diameter of the next.
type Schedule struct {
	Spec Spec
}

// NewSchedule wraps a validated spec into a schedule.
func NewSchedule(s Spec) (Schedule, error) {
	if err := s.Validate(); err != nil {
		return Schedule{}, err
	}
	return Schedule{Spec: s}, nil
}

// Connected reports whether consecutive passes share diameters. A single-pass
// schedule is trivially connected.
func (sc Schedule) Connected() bool {
	ps := sc.Spec.Passes
	for i := 1; i < len(ps); i++ {
		if ps[i].EntryDiameter < ps[i-1].ExitDiameter-1e-9 ||
			ps[i].EntryDiameter > ps[i-1].ExitDiameter+1e-9 {
			return false
		}
	}
	return true
}

// CumulativeExit returns the final exit diameter of the schedule (the exit of
// the last pass).
func (sc Schedule) CumulativeExit() (float64, error) {
	ps := sc.Spec.Passes
	if len(ps) == 0 {
		return 0, errors.New("schedule has no passes")
	}
	return ps[len(ps)-1].ExitDiameter, nil
}

// CumulativeEntry returns the very first entry diameter of the schedule.
func (sc Schedule) CumulativeEntry() (float64, error) {
	ps := sc.Spec.Passes
	if len(ps) == 0 {
		return 0, errors.New("schedule has no passes")
	}
	return ps[0].EntryDiameter, nil
}

// CumulativeGeometry returns a geom.Pass describing the whole schedule from the
// first entry diameter to the last exit diameter, for cumulative-strain maths.
func (sc Schedule) CumulativeGeometry() (geom.Pass, error) {
	entry, err := sc.CumulativeEntry()
	if err != nil {
		return geom.Pass{}, err
	}
	exit, err := sc.CumulativeExit()
	if err != nil {
		return geom.Pass{}, err
	}
	return geom.Pass{
		Geo:      geom.Geometry{EntryDiameter: entry, ExitDiameter: exit},
		CumEntry: entry,
	}, nil
}
