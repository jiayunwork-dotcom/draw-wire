package input

import "errors"

// Clone returns a deep copy of the spec so callers can mutate diameters without
// touching the original loaded document.
func (s Spec) Clone() Spec {
	c := Spec{
		Material:    s.Material,
		FlowStress:  s.FlowStress,
		DieAngleDeg: s.DieAngleDeg,
		Mu:          s.Mu,
	}
	c.Passes = make([]Pass, len(s.Passes))
	copy(c.Passes, s.Passes)
	return c
}

// Normalize fills empty material name, clamps a missing die angle to a sensible
// default, and rejects obviously invalid field combinations. It does NOT alter
// pass diameters; geometry validation is left to Validate.
func (s *Spec) Normalize() error {
	if s.Material == "" {
		s.Material = "unknown"
	}
	if s.DieAngleDeg <= 0 {
		s.DieAngleDeg = 6.0
	}
	if s.FlowStress <= 0 {
		return errors.New("flow stress must be set (positive)")
	}
	if s.Mu < 0 {
		return errors.New("friction must not be negative")
	}
	return nil
}

// Merge appends the passes of other into s, keeping s's material and die
// conditions. The other spec must validate on its own.
func (s *Spec) Merge(other Spec) error {
	if err := other.Validate(); err != nil {
		return err
	}
	s.Passes = append(s.Passes, other.Passes...)
	return nil
}

// WithPass returns a copy of the spec containing only the i-th pass, useful for
// isolating a single stage of a schedule.
func (s Spec) WithPass(i int) (Spec, error) {
	if i < 0 || i >= len(s.Passes) {
		return Spec{}, errors.New("pass index out of range")
	}
	c := s.Clone()
	c.Passes = []Pass{c.Passes[i]}
	return c, nil
}
