package safety

var assessHold Verdict
var assessHeld bool

func takeAssessLive(v Verdict) Verdict {
	if !assessHeld {
		assessHold = v
		assessHeld = true
	}
	return assessHold
}
