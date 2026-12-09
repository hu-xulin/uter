/*
Copyright (C) 2023-2026 Uter.ai

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@uter.ai
*/
package bailianv2

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// BailianV2ScheduleConfig is the operator-owned polling policy (design §14.3).
// Humans confirm this baseline once; running publishes need no human approval.
type BailianV2ScheduleConfig struct {
	Enabled        bool
	IntervalSec    int // 30-300, default 60
	BackoffMaxSec  int // cap for exponential backoff, default 300
	LastRunAt      time.Time
	ConsecutiveErr int
}

func (c BailianV2ScheduleConfig) normalised() BailianV2ScheduleConfig {
	if c.IntervalSec < 30 || c.IntervalSec > 300 {
		c.IntervalSec = 60
	}
	if c.BackoffMaxSec < 30 || c.BackoffMaxSec > 3600 {
		c.BackoffMaxSec = 300
	}
	return c
}

// NextDelay returns the delay before the next probe. Failures use exponential
// backoff capped by BackoffMaxSec (design §15.2 O2).
func NextDelay(cfg BailianV2ScheduleConfig, now time.Time) time.Duration {
	cfg = cfg.normalised()
	if cfg.ConsecutiveErr <= 0 {
		return time.Duration(cfg.IntervalSec) * time.Second
	}
	delay := cfg.IntervalSec
	for i := 0; i < cfg.ConsecutiveErr && delay < cfg.BackoffMaxSec; i++ {
		delay *= 2
	}
	if delay > cfg.BackoffMaxSec {
		delay = cfg.BackoffMaxSec
	}
	return time.Duration(delay) * time.Second
}

// BailianV2Scheduler runs the collect -> parse -> publish pipeline. It is
// idempotent: running twice with unchanged fingerprints does not drift.
type BailianV2Scheduler struct {
	mu        sync.Mutex
	Publisher *BailianV2Publisher
	Config    BailianV2ScheduleConfig
	// fetch is injectable for deterministic tests; defaults to live fetch.
	fetch func(context.Context) (*BailianV2RawSnapshot, error)
	// evidenceSink persists each cycle's audit record (design §15.4 #8).
	evidenceSink CycleEvidenceSink
}

// SyncOnce performs one full cycle. Returns the publish result and whether a
// new snapshot was fetched (false when fingerprint unchanged).
func (s *BailianV2Scheduler) SyncOnce(ctx context.Context) (*BailianV2PublishResult, error) {
	if s == nil || s.Publisher == nil {
		return nil, fmt.Errorf("bailian v2 scheduler: nil publisher")
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	fetch := s.fetch
	if fetch == nil {
		fetch = FetchBailianV2RawSnapshot
	}
	snapshot, err := fetch(ctx)
	if err != nil {
		s.Config.ConsecutiveErr++
		s.Config.LastRunAt = time.Now()
		s.recordCycleEvidence(nil, err)
		return nil, fmt.Errorf("bailian v2 sync fetch: %w", err)
	}
	pkg, err := ParseBailianV2Snapshot(snapshot)
	if err != nil {
		s.Config.ConsecutiveErr++
		s.Config.LastRunAt = time.Now()
		s.recordCycleEvidence(nil, err)
		return nil, fmt.Errorf("bailian v2 sync parse: %w", err)
	}
	result, err := s.Publisher.Publish(snapshot, pkg)
	if err != nil {
		s.Config.ConsecutiveErr++
	} else {
		s.Config.ConsecutiveErr = 0
	}
	s.Config.LastRunAt = time.Now()
	s.recordCycleEvidence(result, err)
	return result, err
}

// Run starts the polling loop until ctx is cancelled. Unknown structures are
// isolated (publish keeps previous snapshot) and never enter a human review
// step; alerts are observability only.
func (s *BailianV2Scheduler) Run(ctx context.Context) error {
	cfg := s.Config.normalised()
	if !cfg.Enabled {
		return fmt.Errorf("bailian v2 scheduler is disabled")
	}
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}
		_, _ = s.SyncOnce(ctx)
		delay := NextDelay(s.Config, time.Now())
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(delay):
		}
	}
}

// BailianV2CycleEvidence is the audit record required by §15.4 #8.
type BailianV2CycleEvidence struct {
	Timestamp     time.Time
	SourceURL     string
	Fingerprint   BailianV2Fingerprint
	ParseVersion  string
	RoundtripDiff int
	PublishStatus string
	FailureReason string
	PublishedAt   time.Time
}

// CycleEvidenceSink persists each cycle's evidence. Kept as an interface so
// tests can assert evidence without a database.
type CycleEvidenceSink interface {
	Record(BailianV2CycleEvidence)
}

func (s *BailianV2Scheduler) recordCycleEvidence(result *BailianV2PublishResult, runErr error) {
	if s.evidenceSink == nil {
		return
	}
	ev := BailianV2CycleEvidence{
		Timestamp:    time.Now(),
		ParseVersion: "v2.4",
	}
	if result != nil {
		ev.PublishStatus = result.Status
		ev.FailureReason = result.Reason
		if result.PublishedAt > 0 {
			ev.PublishedAt = time.Unix(result.PublishedAt, 0)
		}
	}
	if runErr != nil {
		ev.FailureReason = runErr.Error()
	}
	s.evidenceSink.Record(ev)
}

var _ = fmt.Sprintf
