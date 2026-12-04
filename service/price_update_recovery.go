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
	"errors"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/bytedance/gopkg/util/gopool"
	"github.com/shopspring/decimal"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/logger"
	"github.com/uter-ai/uter/model"
)

// PriceUpdateCacheRetryOptionKey 是缓存失效重试调度的唯一配置入口。
// 配置以 JSON 字符串持久化，字段为毫秒字符串与批量上限字符串，
// 禁止在循环里写死间隔或批量大小。
const PriceUpdateCacheRetryOptionKey = "PriceUpdateCacheRetry"

const (
	priceUpdateCacheRetryDefaultInterval = time.Minute
	priceUpdateCacheRetryDefaultLimit    = 50
	priceUpdateCacheRetryMaxLimit        = 500
)

var (
	priceUpdateCacheRetryOnce    sync.Once
	priceUpdateCacheRetryRunning atomic.Bool
)

// PriceUpdateCacheRetryConfig 描述后台重试任务的节奏。空值/非法值回落到
// 安全默认值；批量上限有硬顶，防止一次扫描拖垮发布链路。
type PriceUpdateCacheRetryConfig struct {
	IntervalMS string `json:"interval_ms"`
	BatchLimit string `json:"batch_limit"`
}

func priceUpdateCacheRetryConfig() (time.Duration, int) {
	cfg := PriceUpdateCacheRetryConfig{
		IntervalMS: "60000",
		BatchLimit: "50",
	}
	if raw := strings.TrimSpace(common.GetOption(PriceUpdateCacheRetryOptionKey)); raw != "" {
		_ = common.UnmarshalJsonStr(raw, &cfg)
	}
	interval := parseDurationMs(cfg.IntervalMS, priceUpdateCacheRetryDefaultInterval)
	if interval <= 0 {
		interval = priceUpdateCacheRetryDefaultInterval
	}
	limit, err := strconv.Atoi(strings.TrimSpace(cfg.BatchLimit))
	if err != nil || limit <= 0 {
		limit = priceUpdateCacheRetryDefaultLimit
	}
	if limit > priceUpdateCacheRetryMaxLimit {
		limit = priceUpdateCacheRetryMaxLimit
	}
	return interval, limit
}

// StartPriceUpdateCacheInvalidationRetry 启动 INVALIDATION_PENDING 自动重试。
// 与汇率同步一样仅主节点执行；sync.Once 防重复启动，atomic 单飞防并发重入。
func StartPriceUpdateCacheInvalidationRetry() {
	priceUpdateCacheRetryOnce.Do(func() {
		if !common.IsMasterNode {
			return
		}
		interval, _ := priceUpdateCacheRetryConfig()
		gopool.Go(func() {
			logger.LogInfo(context.Background(), common.LogText("price update cache invalidation retry started: interval=%s", interval))
			runPriceUpdateCacheRetryOnce()
			ticker := time.NewTicker(interval)
			defer ticker.Stop()
			for range ticker.C {
				runPriceUpdateCacheRetryOnce()
			}
		})
	})
}

func runPriceUpdateCacheRetryOnce() {
	if !priceUpdateCacheRetryRunning.CompareAndSwap(false, true) {
		return
	}
	defer priceUpdateCacheRetryRunning.Store(false)

	_, limit := priceUpdateCacheRetryConfig()
	retried, recovered, errs := RetryPendingCacheInvalidations(limit)
	if len(errs) > 0 {
		logger.LogWarn(context.Background(), common.LogText("price update cache invalidation retry had failures: retried=%d recovered=%d errors=%d first=%s",
			retried, recovered, len(errs), errs[0].Error()))
		return
	}
	if retried > 0 {
		logger.LogInfo(context.Background(), common.LogText("price update cache invalidation retry finished: retried=%d recovered=%d", retried, recovered))
	}
}

// PriceUpdateErrorClass 是 §15.11.1 的错误分类。分类决定重试策略，
// 禁止所有错误一律无限重试或一律不重试。
type PriceUpdateErrorClass string

const (
	ErrorTransient PriceUpdateErrorClass = "TRANSIENT"
	ErrorPermanent PriceUpdateErrorClass = "PERMANENT"
	ErrorEvidence  PriceUpdateErrorClass = "EVIDENCE"
	ErrorPolicy    PriceUpdateErrorClass = "POLICY"
	ErrorPublish   PriceUpdateErrorClass = "PUBLISH"
	ErrorCache     PriceUpdateErrorClass = "CACHE"
	ErrorUnknown   PriceUpdateErrorClass = "UNKNOWN"
)

// RetryPolicy 是有限重试配置。参数由系统容量与上游限流决定，
// 通过 option 持久化，禁止写死在重试循环里。
type RetryPolicy struct {
	MaxAttempts  int    `json:"max_attempts"`
	InitialDelay string `json:"initial_delay_ms"`
	MaxDelay     string `json:"max_delay_ms"`
	JitterRatio  string `json:"jitter_ratio"`
}

func DefaultRetryPolicy() RetryPolicy {
	return RetryPolicy{MaxAttempts: 3, InitialDelay: "200", MaxDelay: "5000", JitterRatio: "0.2"}
}

// ClassifyPriceUpdateError 按错误链分类。未知错误归入 UNKNOWN 并有限重试，
// 绝不静默当成 TRANSIENT 无限重试。
func ClassifyPriceUpdateError(err error) PriceUpdateErrorClass {
	if err == nil {
		return ""
	}
	switch {
	case errors.Is(err, ErrPriceUpdateRunConfigDrift), errors.Is(err, ErrPriceUpdateRunAborted),
		errors.Is(err, model.ErrPriceUpdateRunInvalidState), errors.Is(err, ErrPriceUpdateRunConfigDrift):
		return ErrorPolicy
	case errors.Is(err, ErrPricingVersionConflict), errors.Is(err, ErrPublishVerificationFailed),
		errors.Is(err, model.ErrPricingReleaseVersionConflict):
		return ErrorPublish
	case errors.Is(err, ErrCacheInvalidationPending),
		strings.Contains(err.Error(), "cache invalidation"):
		return ErrorCache
	case errors.Is(err, model.ErrPriceUpdateRunSnapshot):
		return ErrorEvidence
	case errors.Is(err, model.ErrPriceUpdateRunNotFound), errors.Is(err, model.ErrPriceUpdateRunConflict):
		return ErrorPermanent
	}
	message := strings.ToLower(err.Error())
	switch {
	case strings.Contains(message, "timeout"), strings.Contains(message, "temporarily"),
		strings.Contains(message, "rate limit"), strings.Contains(message, "connection reset"):
		return ErrorTransient
	case strings.Contains(message, "evidence"), strings.Contains(message, "unverified"),
		strings.Contains(message, "stale"):
		return ErrorEvidence
	case strings.Contains(message, "approval"), strings.Contains(message, "review"):
		return ErrorPolicy
	default:
		return ErrorUnknown
	}
}

// ShouldRetry 决定某类错误是否允许自动重试。
// EVIDENCE 必须重新获取证据后重验，POLICY 必须等待审批，PERMANENT 禁止自动重试。
func ShouldRetry(class PriceUpdateErrorClass, attempt int, policy RetryPolicy) bool {
	if policy.MaxAttempts <= 0 || attempt >= policy.MaxAttempts {
		return false
	}
	switch class {
	case ErrorTransient, ErrorCache, ErrorPublish, ErrorUnknown:
		return true
	default:
		return false
	}
}

// RetryDelay 计算指数退避 + 抖动，全部用十进制字符串配置解析。
func RetryDelay(class PriceUpdateErrorClass, attempt int, policy RetryPolicy, rng *rand.Rand) time.Duration {
	initial := parseDurationMs(policy.InitialDelay, 200*time.Millisecond)
	max := parseDurationMs(policy.MaxDelay, 5*time.Second)
	delay := initial
	for i := 1; i < attempt && delay < max; i++ {
		delay *= 2
	}
	if delay > max {
		delay = max
	}
	jitter := parseJitter(policy.JitterRatio)
	if jitter > 0 && rng != nil {
		spread := float64(delay) * jitter
		delta := (rng.Float64()*2 - 1) * spread
		delay += time.Duration(delta)
		if delay < 0 {
			delay = 0
		}
	}
	return delay
}

func parseDurationMs(raw string, fallback time.Duration) time.Duration {
	// 复用 Decimal 解析避免字符串格式歧义；毫秒整数字符串。
	value, err := decimal.NewFromString(strings.TrimSpace(raw))
	ok := err == nil
	if !ok || value.IsNegative() {
		return fallback
	}
	return time.Duration(value.IntPart()) * time.Millisecond
}

func parseJitter(raw string) float64 {
	value, err := decimal.NewFromString(strings.TrimSpace(raw))
	ok := err == nil
	if !ok || value.IsNegative() {
		return 0
	}
	f, _ := value.Float64()
	return f
}

// RecordPriceUpdateFailure 把失败写入 run 的死信字段，保存 §15.11.4 要求的全部信息。
func RecordPriceUpdateFailure(runID string, from model.PriceUpdateRunStatus, err error, attempt int) error {
	return recordPriceUpdateFailure(runID, from, string(from), err, attempt)
}

func recordPriceUpdateFailure(runID string, from model.PriceUpdateRunStatus, stage string, err error, attempt int) error {
	if strings.TrimSpace(runID) == "" || err == nil {
		return nil
	}
	class := ClassifyPriceUpdateError(err)
	to := model.RunFailed
	action := "MANUAL_REVIEW"
	if class == ErrorPolicy {
		to = model.RunBlocked
		action = "WAIT_APPROVAL"
	} else if class == ErrorEvidence {
		to = model.RunBlocked
		action = "REFETCH_EVIDENCE"
	}
	extra := map[string]any{
		"failed_stage":    stage,
		"error_code":      string(class),
		"error_message":   err.Error(),
		"attempt_count":   attempt,
		"last_attempt_at": time.Now().Unix(),
		"recovery_action": action,
	}
	return model.TransitionPriceUpdateRun(model.DB, runID, from, to, priceUpdateRunActor, extra)
}

// ErrCacheInvalidationPending 表示缓存失效（跨实例通知）失败，可独立重试。
var ErrCacheInvalidationPending = errors.New("pricing cache invalidation pending")

// RetryPendingCacheInvalidations 扫描所有 INVALIDATION_PENDING 的发布记录并重试失效。
// 幂等：成功后只改 CacheStatus；失效本身是 epoch 递增，重复执行只会再次通知，
// 不会重复创建价格版本。失败保留 PENDING 供下次重试。
func RetryPendingCacheInvalidations(limit int) (retried, recovered int, errs []error) {
	if model.DB == nil || limit <= 0 {
		return 0, 0, nil
	}
	var pending []model.PricingRelease
	if err := model.DB.Where("cache_status = ?", "INVALIDATION_PENDING").
		Order("id asc").Limit(limit).Find(&pending).Error; err != nil {
		return 0, 0, []error{err}
	}
	for _, release := range pending {
		retried++
		if err := InvalidatePublishedPricing(PricingReleaseInvalidation{ChannelID: release.ChannelID}); err != nil {
			errs = append(errs, fmt.Errorf("release %s: %w", release.ReleaseID, err))
			continue
		}
		if err := model.DB.Model(&model.PricingRelease{}).
			Where("release_id = ? AND cache_status = ?", release.ReleaseID, "INVALIDATION_PENDING").
			Update("cache_status", "INVALIDATED").Error; err != nil {
			errs = append(errs, err)
			continue
		}
		recovered++
	}
	return retried, recovered, errs
}
