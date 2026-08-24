package geom

import (
	"errors"
	"math"
)

// Summary collects descriptive geometry statistics for a chain of passes so a
// report can show diameters, strains, and area reductions without recomputing
// them repeatedly. All fields are filled by BuildSummary.
type Summary struct {
	EntryDiameter float64
	ExitDiameter  float64
	TotalStrain   float64
	TotalAreaRed  float64
	PerPassStrain []float64
	PerPassAreaRed []float64
	MeanDiameters []float64
}

// BuildSummary computes the geometry summary for a list of passes. It validates
// the chain first and returns an error if any pass is invalid.
func BuildSummary(passes []Geometry) (Summary, error) {
	c := NewChain(passes)
	if err := c.Validate(); err != nil {
		return Summary{}, err
	}
	totalStrain, err := c.TotalLogStrain()
	if err != nil {
		return Summary{}, err
	}
	totalArea, err := c.TotalAreaReduction()
	if err != nil {
		return Summary{}, err
	}
	strains, err := c.PerPassStrain()
	if err != nil {
		return Summary{}, err
	}
	areaReds := make([]float64, 0, len(passes))
	means := make([]float64, 0, len(passes))
	for _, g := range passes {
		ar, e := g.AreaReduction()
		if e != nil {
			return Summary{}, e
		}
		areaReds = append(areaReds, ar)
		means = append(means, g.MeanDiameter())
	}
	entry, _ := c.EntryDiameter()
	exit, _ := c.ExitDiameter()
	return Summary{
		EntryDiameter:  entry,
		ExitDiameter:   exit,
		TotalStrain:    totalStrain,
		TotalAreaRed:   totalArea,
		PerPassStrain:  strains,
		PerPassAreaRed: areaReds,
		MeanDiameters:  means,
	}, nil
}

// ReductionStep describes a single step of a reduction sequence expressed as a
// fractional area reduction target, used when designing a die schedule.
type ReductionStep struct {
	TargetAreaRed float64 // desired r in (0, 1)
}

// ExitForAreaRed returns the exit diameter that achieves the requested area
// reduction r from a given entry diameter: d1 = d0 * sqrt(1 - r).
func ExitForAreaRed(entryDiameter, targetAreaRed float64) (float64, error) {
	if entryDiameter <= 0 {
		return 0, errors.New("entry diameter must be positive")
	}
	if targetAreaRed <= 0 || targetAreaRed >= 1 {
		return 0, errors.New("area reduction target must lie in (0, 1)")
	}
	return entryDiameter * math.Sqrt(1.0-targetAreaRed), nil
}

// AreaRedForExit returns the area reduction r = 1 - (d1/d0)^2 for an exit
// diameter from a given entry diameter.
func AreaRedForExit(entryDiameter, exitDiameter float64) (float64, error) {
	g := Geometry{EntryDiameter: entryDiameter, ExitDiameter: exitDiameter}
	return g.AreaReduction()
}
