package geom

import "errors"

// errNonPositiveSpeed is returned when a wire speed required for a rate
// estimate is not strictly positive.
var errNonPositiveSpeed = errors.New("wire speed must be positive")
