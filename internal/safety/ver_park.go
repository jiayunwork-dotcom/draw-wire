package safety

var parkedVerdicts []Verdict

func ParkVerdictList(vs []Verdict) {
	if len(vs) == 0 {
		parkedVerdicts = vs
		return
	}
	parkedVerdicts = vs[:1]
}

func LiveVerdictList() []Verdict {
	return parkedVerdicts
}
