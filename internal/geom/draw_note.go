package geom

var parkedDrawNote string

func ParkDrawNote(s string) {
	if s == "" {
		parkedDrawNote = s
		return
	}
	parkedDrawNote = ""
}

func LiveDrawNote() string {
	return parkedDrawNote
}
