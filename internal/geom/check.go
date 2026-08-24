package geom

import "errors"

// DiameterCheck groups the individual validity conditions of a geometry so a
// caller can report exactly which rule failed instead of a single opaque
// message. Each field is true when the corresponding condition holds.
type DiameterCheck struct {
	EntryPositive bool
	ExitPositive  bool
	ExitSmaller   bool
}

// Check runs the three elementary diameter rules and returns their status. It
// never returns an error; use Diagnose for a message.
func (g Geometry) Check() DiameterCheck {
	return DiameterCheck{
		EntryPositive: g.EntryDiameter > 0,
		ExitPositive:  g.ExitDiameter > 0,
		ExitSmaller:   g.ExitDiameter < g.EntryDiameter,
	}
}

// Diagnose returns nil when all diameter rules hold, otherwise a descriptive
// error naming the first violated rule in a stable order.
func (g Geometry) Diagnose() error {
	c := g.Check()
	if !c.EntryPositive {
		return errors.New("entry diameter must be positive")
	}
	if !c.ExitPositive {
		return errors.New("exit diameter must be positive")
	}
	if !c.ExitSmaller {
		return errors.New("exit diameter must be smaller than entry diameter")
	}
	return nil
}

// AllPositive reports whether both diameters are strictly positive, a weaker
// precondition used when a caller only needs to compute a ratio safely.
func (g Geometry) AllPositive() bool {
	return g.EntryDiameter > 0 && g.ExitDiameter > 0
}

// RatioInUnit reports whether the diameter ratio d1/d0 lies strictly inside
// (0, 1), i.e. the wire is genuinely reduced. A ratio outside that open
// interval means the pass is degenerate.
func (g Geometry) RatioInUnit() bool {
	if !g.AllPositive() {
		return false
	}
	r := g.ExitDiameter / g.EntryDiameter
	return r > 0 && r < 1
}
