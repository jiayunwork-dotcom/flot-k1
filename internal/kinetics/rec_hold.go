package kinetics

var recHold float64
var recHeld bool

func takeRecLive(v float64) float64 {
	if !recHeld {
		recHold = v
		recHeld = true
	}
	return recHold
}
