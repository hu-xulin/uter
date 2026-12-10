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
package service

import (
	"context"
	"sync"
	"time"

	"github.com/uter-ai/uter/bailianv2"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// bailianV2MirrorScheduler is the single process-wide scheduler instance. The
// on-demand HTTP handler (controller.SyncBailianV2Mirror) keeps its own
// throwaway scheduler so an operator click never races the background loop for
// the publisher mutex; this instance only owns the periodic cadence.
var (
	bailianV2MirrorSchedulerMu sync.Mutex
	bailianV2MirrorScheduler   *bailianv2.BailianV2Scheduler
)

// bailianV2MirrorPublisher builds the publisher with the cache refreshers that
// must run after a successful publish. Without these the front-end keeps
// serving the previous snapshot even though a newer one is already published.
func bailianV2MirrorPublisher() *bailianv2.BailianV2Publisher {
	return &bailianv2.BailianV2Publisher{
		DB: model.DB,
		RefreshCaches: []bailianv2.CacheRefresher{
			func() error {
				// Rebuild the channel cache so the pricing page and any relay
				// path observe the freshly published mirror rows.
				if common.MemoryCacheEnabled {
					model.InitChannelCache()
				}
				model.RefreshPricing()
				return nil
			},
		},
	}
}

// BailianV2MirrorSyncTask keeps the V2 pricing mirror published on a cadence.
//
// Root cause this fixes: the design mandates a 60s automatic probe
// (docs-dev/channel/BAILIAN-PRICING-MATRIX-SYSTEM.md §14.3), but no process
// entry point ever started the scheduler — only the manual POST
// /api/ratio_sync/bailian/v2/sync created a throwaway one. As a result
// bailian_snapshot stayed empty and the mirror page always reported
// "no published mirror snapshot". This task runs one cycle immediately so the
// page has data on first load, then follows NextDelay (60s, exponential
// backoff on failure).
func BailianV2MirrorSyncTask() {
	if model.DB == nil {
		return
	}
	scheduler := bailianV2MirrorSchedulerInstance()
	ctx := context.Background()
	for {
		result, err := scheduler.SyncOnce(ctx)
		if err != nil {
			common.SysError(common.LogText("bailian v2 mirror sync failed: %s", err.Error()))
		} else if result != nil && result.Status != "PUBLISHED" && result.Status != "SKIPPED_UNCHANGED" {
			common.SysLog(common.LogText("bailian v2 mirror sync %s: %s", result.Status, result.Reason))
		}
		delay := bailianv2.NextDelay(scheduler.Config, time.Now())
		time.Sleep(delay)
	}
}

// bailianV2MirrorSchedulerInstance lazily builds and memoises the scheduler so
// the cadence and backoff state survive across cycles.
func bailianV2MirrorSchedulerInstance() *bailianv2.BailianV2Scheduler {
	bailianV2MirrorSchedulerMu.Lock()
	defer bailianV2MirrorSchedulerMu.Unlock()
	if bailianV2MirrorScheduler == nil {
		bailianV2MirrorScheduler = &bailianv2.BailianV2Scheduler{
			Publisher: bailianV2MirrorPublisher(),
			Config: bailianv2.BailianV2ScheduleConfig{
				Enabled:       true,
				IntervalSec:   60,
				BackoffMaxSec: 300,
			},
		}
	}
	return bailianV2MirrorScheduler
}

// RunBailianV2MirrorSyncOnce is the shared entry point used by both the
// background task and the on-demand HTTP handler so they never diverge in the
// publisher's cache-refresh behaviour.
func RunBailianV2MirrorSyncOnce(ctx context.Context) (*bailianv2.BailianV2PublishResult, error) {
	scheduler := &bailianv2.BailianV2Scheduler{
		Publisher: bailianV2MirrorPublisher(),
		Config: bailianv2.BailianV2ScheduleConfig{
			Enabled:     true,
			IntervalSec: 60,
		},
	}
	return scheduler.SyncOnce(ctx)
}
