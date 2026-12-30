package metrics

import (
	"sync"
	"testing"
	"time"
)

func TestClaimTimings(t *testing.T) {
	var samples [sampleCount]time.Duration
	for i := range samples {
		samples[i] = time.Duration(sampleCount-i) * time.Microsecond
	}
	if p95(samples[:]) != 95*time.Microsecond {
		t.Fatal("wrong percentile")
	}
	var batch ClaimTimes
	var wg sync.WaitGroup
	for i := range 205 {
		wg.Go(func() {
			d := time.Duration(i) * time.Microsecond
			batch.Observe(d, d+time.Microsecond)
		})
	}
	wg.Wait()
	if batch.count != 5 {
		t.Fatalf("pending %d", batch.count)
	}
}
