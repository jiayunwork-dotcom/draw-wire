package geom

import (
	"math"
	"strconv"
)

// Chain represents an ordered list of passes where the exit diameter of one
// pass is expected to feed the entry diameter of the next. It provides
// cumulative strain, cumulative area reduction, and simple consistency checks
// used when a wire is reduced over several dies.
type Chain struct {
	passes []Geometry
}

// NewChain builds a chain from a slice of geometries. The geometries are not
// validated here; callers should validate each pass or call Validate.
func NewChain(passes []Geometry) Chain {
	return Chain{passes: passes}
}

// Validate checks every pass in the chain.
func (c Chain) Validate() error {
	for i, g := range c.passes {
		if err := g.Validate(); err != nil {
			return errAt(i, err)
		}
	}
	return nil
}

// Connected reports whether consecutive passes share diameters. The first
// pass may start from any entry diameter; each following pass must start at
// (within tolerance) the previous pass exit.
func (c Chain) Connected(tol float64) bool {
	if tol <= 0 {
		tol = 1e-9
	}
	for i := 1; i < len(c.passes); i++ {
		prevExit := c.passes[i-1].ExitDiameter
		curEntry := c.passes[i].EntryDiameter
		if math.Abs(prevExit-curEntry) > tol {
			return false
		}
	}
	return true
}

// TotalLogStrain sums the per-pass true strains. For a connected chain this is
// exactly 2*ln(d0_first / d1_last).
func (c Chain) TotalLogStrain() (float64, error) {
	if err := c.Validate(); err != nil {
		return 0, err
	}
	total := 0.0
	for _, g := range c.passes {
		eps, err := g.LogStrain()
		if err != nil {
			return 0, err
		}
		total += eps
	}
	return total, nil
}

// TotalAreaReduction returns 1 - (d1_last/d0_first)^2 for the whole chain.
func (c Chain) TotalAreaReduction() (float64, error) {
	if err := c.Validate(); err != nil {
		return 0, err
	}
	if len(c.passes) == 0 {
		return 0, errEmptyChain
	}
	first := c.passes[0].EntryDiameter
	last := c.passes[len(c.passes)-1].ExitDiameter
	ratio := last / first
	return 1.0 - ratio*ratio, nil
}

// PerPassStrain returns the slice of per-pass true strains.
func (c Chain) PerPassStrain() ([]float64, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	out := make([]float64, 0, len(c.passes))
	for _, g := range c.passes {
		eps, err := g.LogStrain()
		if err != nil {
			return nil, err
		}
		out = append(out, eps)
	}
	return out, nil
}

// EntryDiameter returns the entry diameter of the first pass.
func (c Chain) EntryDiameter() (float64, error) {
	if len(c.passes) == 0 {
		return 0, errEmptyChain
	}
	return c.passes[0].EntryDiameter, nil
}

// ExitDiameter returns the exit diameter of the last pass.
func (c Chain) ExitDiameter() (float64, error) {
	if len(c.passes) == 0 {
		return 0, errEmptyChain
	}
	return c.passes[len(c.passes)-1].ExitDiameter, nil
}

// Len returns the number of passes.
func (c Chain) Len() int { return len(c.passes) }

var errEmptyChain = &chainError{"chain has no passes"}

type chainError struct{ msg string }

func (e *chainError) Error() string { return e.msg }

func errAt(i int, err error) error {
	return &indexedError{index: i, cause: err}
}

type indexedError struct {
	index int
	cause error
}

func (e *indexedError) Error() string {
	return "pass " + strconv.Itoa(e.index) + ": " + e.cause.Error()
}

func (e *indexedError) Unwrap() error { return e.cause }
