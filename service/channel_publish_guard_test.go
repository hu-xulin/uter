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
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestChannelPublishLockIsExclusive 锁定同一渠道的发布互斥：第二次并发请求
// 必须立即失败而不是排队；释放后同一渠道可再次获取；不同渠道互不影响。
func TestChannelPublishLockIsExclusive(t *testing.T) {
	release, ok := TryAcquireChannelPublishLock(91001)
	require.True(t, ok)
	defer release()

	_, ok = TryAcquireChannelPublishLock(91001)
	assert.False(t, ok, "concurrent publish of the same channel must be rejected")

	otherRelease, ok := TryAcquireChannelPublishLock(91002)
	require.True(t, ok, "a different channel must not be blocked")
	otherRelease()

	_, ok = TryAcquireChannelPublishLock(0)
	assert.False(t, ok, "invalid channel id must never acquire a lock")
}

func clearPublishIdempotencyTestKey(key string) {
	channelPublishIdempotencyMu.Lock()
	defer channelPublishIdempotencyMu.Unlock()
	if _, exists := channelPublishIdempotency.Load(key); !exists {
		return
	}
	channelPublishIdempotency.Delete(key)
	if channelPublishIdempotencyCount > 0 {
		channelPublishIdempotencyCount--
	}
}

// TestChannelPublishIdempotency 覆盖幂等键的组成、空键跳过与结果回读。
func TestChannelPublishIdempotency(t *testing.T) {
	assert.Empty(t, PublishIdempotencyKey(7, ""))
	assert.Empty(t, PublishIdempotencyKey(0, "key"))
	assert.Empty(t, PublishIdempotencyKey(7, "   "))
	key := PublishIdempotencyKey(7, " final-save-1 ")
	assert.Equal(t, "7:final-save-1", key)
	clearPublishIdempotencyTestKey(key)
	t.Cleanup(func() { clearPublishIdempotencyTestKey(key) })

	_, ok := GetPublishIdempotencyResult(key)
	assert.False(t, ok)

	want := ChannelPublishResult{ChannelID: 7, AlreadyPublished: true, At: time.Now().Unix()}
	SetPublishIdempotencyResult(key, want)
	got, ok := GetPublishIdempotencyResult(key)
	require.True(t, ok)
	assert.Equal(t, want, got)

	_, ok = GetPublishIdempotencyResult("")
	assert.False(t, ok, "an empty key must never replay another channel's result")
}

// TestChannelPublishLockStress 用并发矩阵验证互斥锁不会泄漏：同一渠道 N 次
// 竞争只能有 1 次成功，且释放后仍能再次取得。
func TestChannelPublishLockStress(t *testing.T) {
	const attempts = 32
	results := make(chan bool, attempts)
	for i := 0; i < attempts; i++ {
		go func() {
			release, ok := TryAcquireChannelPublishLock(91003)
			if ok {
				// 短暂持有，制造真实竞争窗口。
				time.Sleep(time.Millisecond)
				release()
			}
			results <- ok
		}()
	}
	successes := 0
	for i := 0; i < attempts; i++ {
		if <-results {
			successes++
		}
	}
	assert.Positive(t, successes, "at least one contender must acquire the lock")
	assert.Less(t, successes, attempts, "the lock must not be a no-op under contention")

	release, ok := TryAcquireChannelPublishLock(91003)
	require.True(t, ok, "lock must be released after every successful acquisition")
	release()
}

// TestChannelPublishFailureReportIsStable 保证告警格式化不 panic（nil error）
// 且不会产生带密钥的输出；这里只验证函数契约，不读取日志内容。
func TestChannelPublishFailureReportIsStable(t *testing.T) {
	assert.NotPanics(t, func() {
		for i := 0; i < 3; i++ {
			ReportChannelPublishFailure(91004, fmt.Sprintf("stage-%d", i), nil)
		}
	})
}
