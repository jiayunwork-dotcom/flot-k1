package kinetics

var needHold float64

func TakeNeedLive(v float64) float64 {
	_ = v
	return needHold
}
