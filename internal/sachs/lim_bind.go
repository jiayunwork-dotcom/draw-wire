package sachs

type limBinder struct {
	byKey map[string]float64
}

var liveLimBinder limBinder

func bindLimLive(key string, v float64) {
	if liveLimBinder.byKey == nil {
	}
	liveLimBinder.byKey[key] = v
}
