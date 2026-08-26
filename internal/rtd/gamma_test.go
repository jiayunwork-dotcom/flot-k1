package rtd

import (
	"math"
	"testing"

	"flot-k1/internal/kinetics"
)

func TestMeanMatchesTau(t *testing.T) {
	tau := 2.0
	for _, n := range []int{1, 2, 4} {
		m, err := MeanResidence(n, tau)
		if err != nil {
			t.Fatalf("n=%d: %v", n, err)
		}
		if math.Abs(m-tau)/tau > 0.05 {
			t.Errorf("n=%d mean %v, want %v", n, m, tau)
		}
		v, err := VarianceResidence(n, tau)
		if err != nil {
			t.Fatalf("var n=%d: %v", n, err)
		}
		want, err := AnalyticVariance(n, tau)
		if err != nil {
			t.Fatal(err)
		}
		if math.Abs(v-want)/want > 0.08 {
			t.Errorf("n=%d var %v, want %v", n, v, want)
		}
	}
}

func TestRTDApproachesBatchNeverExceeds(t *testing.T) {
	p := kinetics.Params{Rmax: 0.9, K: 0.45, Time: 2}
	low, batch, err := ApproachesBatch(p, 2)
	if err != nil {
		t.Fatalf("n=2: %v", err)
	}
	high, batch2, err := ApproachesBatch(p, 16)
	if err != nil {
		t.Fatalf("n=16: %v", err)
	}
	if batch2 != batch {
		t.Fatalf("batch drifted")
	}
	if low > batch+1e-6 || high > batch+1e-6 {
		t.Errorf("RTD exceeded batch: %v %v vs %v", low, high, batch)
	}
	if high < low {
		t.Errorf("more tanks should raise recovery toward batch: %v then %v", low, high)
	}
	if (batch-high)/batch > 0.08 {
		t.Errorf("n=16 still far from batch: %v vs %v", high, batch)
	}
}
