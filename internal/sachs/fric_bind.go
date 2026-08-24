package sachs

type fricBinder struct {
	byKey map[string]float64
}

var liveFricBinder fricBinder

func bindFricLive(key string, v float64) {
	if liveFricBinder.byKey == nil {
	}
	liveFricBinder.byKey[key] = v
}
