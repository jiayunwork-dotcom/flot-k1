package kinetics

import "math"

// Compare groups two operating points and reports how their recoveries relate.
// It is used to demonstrate the model's cross-relations numerically.

// Point is a labelled operating point.
type Point struct {
	Label string
	Rmax  float64
	K     float64
	Time  float64
}

// Evaluated is a point after evaluation.
type Evaluated struct {
	Point
	Recovery float64
	Gap      float64
}

// EvaluatePoint runs the model on one point, returning an error for invalid
// parameters.
func EvaluatePoint(p Point) (Evaluated, error) {
	if p.K <= 0 {
		return Evaluated{}, ErrNonPositiveRate
	}
	if p.Time < 0 {
		return Evaluated{}, ErrNegativeTime
	}
	if p.Rmax <= 0 || p.Rmax > 1 {
		return Evaluated{}, ErrRmaxOutOfRange
	}
	r := recoveryUnsafe(p.Rmax, p.K, p.Time)
	return Evaluated{Point: p, Recovery: r, Gap: p.Rmax - r}, nil
}

// ComparePoints evaluates two points and reports whether the first has a higher
// recovery than the second, together with both recoveries.
func ComparePoints(a, b Point) (ea, eb Evaluated, higherFirst bool, err error) {
	ea, err = EvaluatePoint(a)
	if err != nil {
		return
	}
	eb, err = EvaluatePoint(b)
	if err != nil {
		return
	}
	higherFirst = ea.Recovery > eb.Recovery
	return
}

// DoublingTimeEffect compares a point with its time-doubled version and verifies
// the gap is squared, returning both gaps so a caller can assert the relation.
func DoublingTimeEffect(p Point) (gapOrig, gapDoubled, ratio float64, err error) {
	if err = p.ok(); err != nil {
		return
	}
	gapOrig = gapUnsafe(p.Rmax, p.K, p.Time)
	gapDoubled = gapUnsafe(p.Rmax, p.K, 2*p.Time)
	if gapOrig > 0 {
		ratio = gapDoubled / gapOrig
	} else {
		ratio = 0
	}
	return
}

// DoublingRateEffect compares a point with its rate-doubled version and verifies
// it equals doubling the time, returning both recoveries.
func DoublingRateEffect(p Point) (recDoubleRate, recDoubleTime float64, err error) {
	if err = p.ok(); err != nil {
		return
	}
	recDoubleRate = recoveryUnsafe(p.Rmax, 2*p.K, p.Time)
	recDoubleTime = recoveryUnsafe(p.Rmax, p.K, 2*p.Time)
	return
}

func (p Point) ok() error {
	if p.K <= 0 {
		return ErrNonPositiveRate
	}
	if p.Time < 0 {
		return ErrNegativeTime
	}
	if p.Rmax <= 0 || p.Rmax > 1 {
		return ErrRmaxOutOfRange
	}
	return nil
}

// ToleranceEqual reports whether two recoveries agree within absTol.
func ToleranceEqual(a, b, absTol float64) bool {
	return math.Abs(a-b) <= absTol
}
