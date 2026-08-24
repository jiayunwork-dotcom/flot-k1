package series

// MetalMass converts a recovery and feed grade into a metal mass balance.
//
// The feed grade is the mass fraction of valuable metal in the incoming pulp.
// For a feed mass m the metal in the feed is m * grade. The metal reporting to
// the concentrate is feedMetal * recovery, and the metal lost to tailings is
// feedMetal * (1 - recovery). The grade never enters the rate constant k; it
// only scales the absolute masses.
type MetalMass struct {
	FeedMass     float64
	FeedGrade    float64
	ConcMetal    float64
	TailMetal    float64
	ConcMass     float64
	TailMass     float64
}

// Balance computes the metal mass split for a given total recovery.
//
// The concentrate mass is taken as feedMass * recovery (the produced concentrate
// mass fraction). The tailings mass is the remainder. Concentrate and tailings
// metal follow from the overall recovery applied to the feed metal.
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

// ConcentrateGrade returns the grade (mass fraction of metal) in the concentrate
// stream. It is concMetal / concMass. When the concentrate mass is zero it
// returns 0 to avoid division by zero.
func (m MetalMass) ConcentrateGrade() float64 {
	if m.ConcMass <= 0 {
		return 0
	}
	return m.ConcMetal / m.ConcMass
}

// TailingsGrade returns the grade in the tailings stream.
func (m MetalMass) TailingsGrade() float64 {
	if m.TailMass <= 0 {
		return 0
	}
	return m.TailMetal / m.TailMass
}

// RecoveryFromMetal inverts the metal balance: given feed metal and concentrate
// metal it returns the implied recovery. A zero feed metal yields 0.
func RecoveryFromMetal(feedMetal, concMetal float64) float64 {
	if feedMetal <= 0 {
		return 0
	}
	return concMetal / feedMetal
}
