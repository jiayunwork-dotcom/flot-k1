package kinetics

var gapHold float64
var gapHeld bool

func takeGapLive(v float64) float64 {
	if !gapHeld {
		gapHold = v
		gapHeld = true
	}
	return gapHold
}
