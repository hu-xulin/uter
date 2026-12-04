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
	"strings"
	"sync"
	"time"

	"github.com/uter-ai/uter/common"
)

// 发布保护分三层：进程内互斥防止同一渠道的并发发布互相覆盖；幂等键让
// 重试的最终保存返回同一个结果；告警把失败推到运维可见的日志。
// 渠道状态自身仍是跨实例幂等的最终防线（已启用渠道直接返回 already_published）。

var channelPublishLocks sync.Map // map[int]*sync.Mutex

// TryAcquireChannelPublishLock 尝试取得单个渠道的发布权。
// 未取得时调用方必须立即返回冲突，不得排队等待后再写库。
func TryAcquireChannelPublishLock(channelID int) (func(), bool) {
	if channelID <= 0 {
		return nil, false
	}
	entry, _ := channelPublishLocks.LoadOrStore(channelID, &sync.Mutex{})
	mu, ok := entry.(*sync.Mutex)
	if !ok || !mu.TryLock() {
		return nil, false
	}
	return mu.Unlock, true
}

// ChannelPublishResult 是幂等键对应的结果快照。
type ChannelPublishResult struct {
	ChannelID        int   `json:"channel_id"`
	AlreadyPublished bool  `json:"already_published"`
	At               int64 `json:"at"`
}

const maxPublishIdempotencyEntries = 1024

var channelPublishIdempotency sync.Map // map[string]ChannelPublishResult
var channelPublishIdempotencyCount int64
var channelPublishIdempotencyMu sync.Mutex

// PublishIdempotencyKey 由渠道 ID 与请求头 Idempotency-Key 组成。
// 空键返回空串：调用方据此跳过幂等缓存，保持无请求头时的原有行为。
func PublishIdempotencyKey(channelID int, requestKey string) string {
	key := strings.TrimSpace(requestKey)
	if channelID <= 0 || key == "" {
		return ""
	}
	return fmt.Sprintf("%d:%s", channelID, key)
}

// GetPublishIdempotencyResult 读取幂等键对应的结果。
func GetPublishIdempotencyResult(key string) (ChannelPublishResult, bool) {
	if key == "" {
		return ChannelPublishResult{}, false
	}
	value, ok := channelPublishIdempotency.Load(key)
	if !ok {
		return ChannelPublishResult{}, false
	}
	result, ok := value.(ChannelPublishResult)
	return result, ok
}

// SetPublishIdempotencyResult 记录一次成功发布。容量超限时整表清空：
// 这是重试去重缓存，不是持久化账本，丢失最旧条目只会让一次重试重新执行，
// 不会造成重复计费或状态错误。
func SetPublishIdempotencyResult(key string, result ChannelPublishResult) {
	if key == "" {
		return
	}
	channelPublishIdempotencyMu.Lock()
	defer channelPublishIdempotencyMu.Unlock()
	if channelPublishIdempotencyCount >= maxPublishIdempotencyEntries {
		channelPublishIdempotency.Range(func(k, _ any) bool {
			channelPublishIdempotency.Delete(k)
			return true
		})
		channelPublishIdempotencyCount = 0
	}
	if _, exists := channelPublishIdempotency.Load(key); !exists {
		channelPublishIdempotencyCount++
	}
	channelPublishIdempotency.Store(key, result)
}

// ReportChannelPublishFailure 输出发布失败告警。只记录阶段与原因，
// 不回显任何凭据；具体错误仍由调用方原样返回给前端。
func ReportChannelPublishFailure(channelID int, stage string, err error) {
	common.SysError(fmt.Sprintf(
		"channel publish failed channel=%d stage=%s err=%v at=%d",
		channelID, strings.TrimSpace(stage), err, time.Now().Unix(),
	))
}
