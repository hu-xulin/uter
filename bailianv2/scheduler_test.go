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
	"testing"
	"time"
)

func TestNextDelayBackoffAndCap(t *testing.T) {
	cfg := BailianV2ScheduleConfig{Enabled: true, IntervalSec: 60, BackoffMaxSec: 300}
	if got := NextDelay(cfg, time.Now()); got != 60*time.Second {
		t.Fatalf("no-error delay should be 60s, got %v", got)
	}
	cfg.ConsecutiveErr = 1
	if got := NextDelay(cfg, time.Now()); got != 120*time.Second {
		t.Fatalf("1-error delay should be 120s, got %v", got)
	}
	cfg.ConsecutiveErr = 3
	if got := NextDelay(cfg, time.Now()); got != 300*time.Second {
		t.Fatalf("delay should cap at 300s, got %v", got)
	}
}

func TestNextDelayClampsInterval(t *testing.T) {
	cfg := BailianV2ScheduleConfig{IntervalSec: 5, BackoffMaxSec: 10}
	got := NextDelay(cfg, time.Now())
	if got != 60*time.Second {
		t.Fatalf("out-of-range interval must default to 60s, got %v", got)
	}
}

type recordingSink struct{ events []BailianV2CycleEvidence }

func (r *recordingSink) Record(ev BailianV2CycleEvidence) { r.events = append(r.events, ev) }

func TestSchedulerSyncOnceIdempotent(t *testing.T) {
	db := newBailianV2PublisherDB(t)
	snap := testSnapshot(minimalPricingHTML)
	sink := &recordingSink{}
	s := &BailianV2Scheduler{
		Publisher: &BailianV2Publisher{DB: db},
		Config:    BailianV2ScheduleConfig{Enabled: true, IntervalSec: 60},
		fetch: func(context.Context) (*BailianV2RawSnapshot, error) {
			return snap, nil
		},
		evidenceSink: sink,
	}
	first, err := s.SyncOnce(context.Background())
	if err != nil {
		t.Fatalf("first sync: %v", err)
	}
	if first.Status != "PUBLISHED" {
		t.Fatalf("first sync must publish, got %+v", first)
	}
	second, err := s.SyncOnce(context.Background())
	if err != nil {
		t.Fatalf("second sync: %v", err)
	}
	if second.Status != "SKIPPED_UNCHANGED" {
		t.Fatalf("second sync must be idempotent, got %+v", second)
	}
	if len(sink.events) != 2 {
		t.Fatalf("each cycle must emit evidence, got %d", len(sink.events))
	}
	if s.Config.ConsecutiveErr != 0 {
		t.Fatalf("successful cycles must reset consecutive errors, got %d", s.Config.ConsecutiveErr)
	}
}

func TestSchedulerRecordsFetchFailure(t *testing.T) {
	db := newBailianV2PublisherDB(t)
	sink := &recordingSink{}
	s := &BailianV2Scheduler{
		Publisher: &BailianV2Publisher{DB: db},
		Config:    BailianV2ScheduleConfig{Enabled: true, IntervalSec: 60},
		fetch: func(context.Context) (*BailianV2RawSnapshot, error) {
			return nil, context.DeadlineExceeded
		},
		evidenceSink: sink,
	}
	_, err := s.SyncOnce(context.Background())
	if err == nil {
		t.Fatal("fetch failure must be returned")
	}
	if s.Config.ConsecutiveErr != 1 {
		t.Fatalf("fetch failure must increment consecutive errors, got %d", s.Config.ConsecutiveErr)
	}
	if len(sink.events) != 1 || sink.events[0].FailureReason == "" {
		t.Fatalf("fetch failure must emit evidence with reason: %+v", sink.events)
	}
}
