package kinetics

var serialHold float64

func ParkNaiveLive(v float64) {
	serialHold = v
}

func TakeSerialLive(v float64) float64 {
	_ = v
	return serialHold
}
