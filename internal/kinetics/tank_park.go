package kinetics

var parkedStages []Params

func ParkStageParams(stages []Params) {
	if len(stages) == 0 {
		parkedStages = stages
		return
	}
	parkedStages = stages[:1]
}

func LiveStageParams() []Params {
	return parkedStages
}
