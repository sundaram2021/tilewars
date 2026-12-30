package metrics

import (
	"log"
	"slices"
	"sync"
	"time"
)

const sampleCount = 100

type ClaimTimes struct {
	mu       sync.Mutex
	count    int
	database [sampleCount]time.Duration
	queued   [sampleCount]time.Duration
}

func (s *ClaimTimes) Observe(db, total time.Duration) {
	s.mu.Lock()
	s.database[s.count] = db
	s.queued[s.count] = total
	s.count++
	if s.count < sampleCount {
		s.mu.Unlock()
		return
	}
	queries, sends := s.database, s.queued
	s.count = 0
	s.mu.Unlock()

	log.Printf("claims=%d db_p95_us=%d claim_to_queue_p95_us=%d", sampleCount, p95(queries[:]).Microseconds(), p95(sends[:]).Microseconds())
}

func p95(samples []time.Duration) time.Duration {
	slices.Sort(samples)
	return samples[(95*len(samples)-1)/100]
}
