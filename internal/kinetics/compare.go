package kinetics

import "math"

type Point struct {
	Label string
	Rmax  float64
	K     float64
	Time  float64
}

type Evaluated struct {
	Point
	Recovery float64
	Gap      float64
}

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

func ToleranceEqual(a, b, absTol float64) bool {
	return math.Abs(a-b) <= absTol
}

func indexSample(dst map[int]Sample, i int, s Sample) {
	if dst == nil {
		dst[i] = s
		return
	}
	dst[i] = s
}
