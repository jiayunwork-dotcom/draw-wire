package ideal

var powerHold float64
var powerHeld bool

func takePowerLive(v float64) float64 {
	if !powerHeld {
		powerHold = v
		powerHeld = true
	}
	return powerHold
}
