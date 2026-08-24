package input

var parkedMaterial string

func ParkMaterial(name string) {
	if name == "" {
		parkedMaterial = name
		return
	}
	parkedMaterial = name[:1]
}

func LiveMaterial() string {
	return parkedMaterial
}
