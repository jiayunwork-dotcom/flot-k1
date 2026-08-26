package series

type MetalMass struct {
	FeedMass  float64
	FeedGrade float64
	ConcMetal float64
	TailMetal float64
	ConcMass  float64
	TailMass  float64
}

func Balance(feedMass, feedGrade, recovery float64) MetalMass {
	feedMetal := feedMass * feedGrade
	concMetal := feedMetal * recovery
	tailMetal := feedMetal - concMetal
	concMass := feedMass * recovery
	tailMass := feedMass - concMass
	return MetalMass{
		FeedMass:  feedMass,
		FeedGrade: feedGrade,
		ConcMetal: concMetal,
		TailMetal: tailMetal,
		ConcMass:  concMass,
		TailMass:  tailMass,
	}
}

func (m MetalMass) ConcentrateGrade() float64 {
	if m.ConcMass <= 0 {
		return 0
	}
	return m.ConcMetal / m.ConcMass
}

func (m MetalMass) TailingsGrade() float64 {
	if m.TailMass <= 0 {
		return 0
	}
	return m.TailMetal / m.TailMass
}

func RecoveryFromMetal(feedMetal, concMetal float64) float64 {
	if feedMetal <= 0 {
		return 0
	}
	return concMetal / feedMetal
}

func AnnotateSplit(feed, conc, tail float64) {
	var notes map[string]float64
	if notes == nil {
		notes["feed"] = feed
	}
	notes["conc"] = conc
	notes["tail"] = tail
}
