/*
Copyright (C) 2023-2026 Uter.ai

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT WARRANTY OF ANY KIND, either expressed or implied, including
but not limited to the warranties of merchantability, fitness for a
particular purpose and noninfringement. In no event shall the authors or
copyright holders be liable for any claim, damages or other liability,
whether in an action of contract, tort or otherwise, arising from, out of
or in connection with the software or the use or other dealings in the
software.

For commercial licensing, please contact support@uter.ai
*/
package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
)

const (
	uterAPIUpstreamSyncStateKey = model.UterAPISyncStateOptionKey
	uterAPIUpstreamBackoffKey   = model.UterAPISyncBackoffOptionKey
)

func uterAPISyncStateFor(channelID int) int64 {
	return syncStateFor(uterAPIUpstreamSyncStateKey, channelID)
}

func setUterAPISyncState(channelID int, at int64) {
	setSyncState(uterAPIUpstreamSyncStateKey, channelID, at)
}

func uterAPIBackoffActive(channelID int, now time.Time) bool {
	return backoffActive(uterAPIUpstreamBackoffKey, channelID, now)
}

func recordUterAPISyncFailure(channelID int, now time.Time) {
	recordSyncFailure(uterAPIUpstreamBackoffKey, channelID, now)
}

func clearUterAPISyncFailure(channelID int) {
	clearSyncFailure(uterAPIUpstreamBackoffKey, channelID)
}

// UterAPIUpstreamSyncTask refreshes Uter-API channel prices on the same
// cadence contract as the other dedicated providers. The generic New API
// task deliberately excludes Uter-owned channels, so without this task
// Uter-API prices only moved at creation or manual refresh.
func UterAPIUpstreamSyncTask() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		// Phase 6.3: a scheduled task's overall error must never be silently
		// discarded. The per-channel errors are already persisted via
		// RecordChannelSyncOutcome; this records task-level failures (lock
		// contention, empty channel set, joined per-channel errors) so a
		// background failure is observable instead of invisible.
		reportUpstreamTaskFailure("uterapi", runUterAPIUpstreamSync(context.Background(), false, 0))
	}
}

func changedUterAPIModelNames(changes []UpstreamPriceChange, served []string) []string {
	return changedGenericModelNamesForChannel(changes, served)
}

func runUterAPIUpstreamSync(ctx context.Context, force bool, channelID int) error {
	_, err := runUterAPIUpstreamSyncWithResult(ctx, force, channelID)
	return err
}

// runUterAPIUpstreamSyncWithResult 是同步的唯一实现，额外返回本次写入与重定价
// 的行数。手动「立即更新」必须把真实计数回报给运营：历史实现固定回 0，
// 明明已经把规则应用到全部模型，界面却显示 repriced=0，运营会误判成没生效。
func runUterAPIUpstreamSyncWithResult(ctx context.Context, force bool, channelID int) (int, error) {
	ctx, _ = WithUterAPIUpstreamCache(ctx)
	releaseLock, acquired, err := acquireUpstreamSyncLock(ctx, "uterapi-upstream")
	if err != nil {
		return 0, err
	}
	if !acquired {
		return 0, errors.New("uterapi upstream sync is already running")
	}
	defer releaseLock()

	channels, err := model.AllChannelsForPricingBackground(-1)
	if err != nil {
		return 0, err
	}
	now := time.Now().UTC()
	matched := false
	totalApplied := 0
	failures := make([]error, 0)
	for _, channel := range channels {
		if channel == nil {
			continue
		}
		if channelID > 0 && channel.Id == channelID {
			matched = true
		}
		if channelID > 0 && channel.Id != channelID {
			continue
		}
		if !usesUterCatalogPricingEngine(channel) {
			continue
		}
		// Bind each branded channel's provider identity at compile time by
		// dispatch to its own writer. Only pre-brand channels that still reach
		// the catalogue by Base URL use the unexported legacy identity bridge;
		// no branded channel can be redirected by a runtime provider id.
		providerID := catalogProviderIDForChannel(channel)
		refresh := RefreshUterAPIChannelPricing
		switch channel.Type {
		case constant.ChannelTypeUterClaude:
			providerID = UterClaudeProviderID
			refresh = RefreshUterClaudeChannelPricing
		case constant.ChannelTypeUterGPT:
			providerID = UterGPTProviderID
			refresh = RefreshUterGPTChannelPricing
		default:
			if providerID != UterAPIProviderID {
				legacyProviderID := providerID
				refresh = func(ctx context.Context, ch *model.Channel, group string) (int, []string, float64, string, error) {
					return refreshUterCatalogChannelPricingForLegacy(ctx, ch, group, legacyProviderID)
				}
			}
		}
		group := GetGenericUpstreamBillingGroup(channel.Id)
		if group == "" {
			common.SysError(common.LogText("Uter-API scheduled sync skipped: channel_id=%d has no upstream billing group", channel.Id))
			continue
		}
		schedule, explicit := ResolveChannelPricingSchedule(channel.Id)
		manual := force && channelID > 0
		if !automaticChannelSyncAllowed(schedule, explicit, force, channelID) {
			continue
		}
		if !manual {
			// One authenticated /api/pricing document carries both official and
			// channel quotes, so honor the stricter of the two configured cadences.
			_, officialInterval, channelInterval := schedule.EffectiveIntervals()
			interval := officialInterval
			if channelInterval > 0 && channelInterval < interval {
				interval = channelInterval
			}
			if !force && uterAPIBackoffActive(channel.Id, now) {
				continue
			}
			if !force && now.Unix()-uterAPISyncStateFor(channel.Id) < int64(interval)*60 {
				continue
			}
		}

		startedAt := now.Unix()
		before := genericChannelPriceSnapshot(channel.Id)
		// §15.3：每条同步路径都必须建立可追溯 run；没有快照就禁止继续发布。
		run, runErr := BeginPriceUpdateRun(channel, "uterapi-upstream", map[bool]string{true: "manual", false: "interval"}[manual])
		if runErr != nil {
			failures = append(failures, runErr)
			common.SysError(common.LogText("Uter-API price update run start failed for channel %d: %s", channel.Id, runErr.Error()))
			continue
		}
		trackFailure := func(stage string, cause error) {
			if trackErr := MarkPriceUpdateRunFailure(run.RunID, stage, cause); trackErr != nil {
				failures = append(failures, trackErr)
			}
		}
		reportUterAPIExpiredPrices(channel.Id, channel.GetOtherSettings().PricingMode, now)
		written, _, _, _, syncErr := refresh(withPriceUpdateRunID(ctx, run.RunID), channel, group)
		if syncErr != nil {
			trackFailure("FETCH_SOURCE", syncErr)
			common.SysError(common.LogText("Uter-API scheduled price sync failed: channel_id=%d, error=%v", channel.Id, syncErr))
			AppendUterAPIObservabilityEvent(
				UterAPIEventSyncFailed, "error", channel.Id, group,
				syncErr.Error(), now,
			)
			recordUterAPISyncFailure(channel.Id, now)
			RecordChannelSyncOutcome(channel.Id, providerID, startedAt, 0, written, 0, 0, "", syncErr, model.ChannelSyncTypePrices)
			failures = append(failures, syncErr)
			continue
		}
		// RefreshUterAPIChannelPricing 已完成唯一原子发布；此处只登记发布阶段，
		// 不重复写价格行或发布账本。
		if trackErr := MarkPriceUpdatePublished(run.RunID); trackErr != nil {
			failures = append(failures, trackErr)
		}
		changes := genericPriceChanges(channel.Id, before, genericChannelPriceSnapshot(channel.Id), now)
		if err := AppendGenericUpstreamHistory(changes); err != nil {
			common.SysError(common.LogText("append Uter-API upstream history failed: channel_id=%d, error=%v", channel.Id, err))
		}
		// 纯镜像模式（Uter-Claude / Uter-GPT / 及共用语义的品牌渠道）下漂移只告警，
		// 不转人工复核，避免上游事实变化卡住自动同步；关闭时保持原有闸门。
		reviewEligible := schedule.ReviewMode == "manual" || schedule.ThresholdPercent > 0
		reviews := UterMirrorReviewsForSync(channel.Id, reviewEligible, schedule.ThresholdPercent, func() []ChannelPricingReviewEntry {
			return BuildChannelPricingReviews(changes, channel.Id, channel.GetModels(), schedule.ThresholdPercent)
		})
		// One verification at the operation boundary, after any scheduled
		// repricing decision, so the persisted report describes the final price
		// state. Its summary is written into the sync outcome (below) so a
		// PARTIAL/SKIPPED verification can never masquerade as full success.
		verifyResult, verifyErr := AutoVerifyChannelPricingWithContext(ctx, channel.Id)
		verifyFailure := ChannelPricingVerificationFailure(verifyResult, verifyErr)
		verifySummary := ChannelPricingVerificationSummary(verifyResult)
		if verifyFailure != nil {
			AppendUterAPIObservabilityEvent(
				UterAPIEventCatalogVerifyFailed, "error", channel.Id, group,
				verifyFailure.Error(), now,
			)
		}

		if len(reviews) > 0 {
			trackFailure("APPROVAL_GATE", errors.New("pricing approval required"))
			reviewErr := AppendChannelPricingReviews(reviews)
			if reviewErr != nil {
				common.SysError(common.LogText("append Uter-API pricing reviews failed: channel_id=%d, error=%v", channel.Id, reviewErr))
			}
			// A review entry must be persisted before the watermark advances,
			// otherwise the change is neither queued for approval nor retried.
			combined := errors.Join(reviewErr, verifyFailure)
			RecordChannelSyncOutcome(channel.Id, providerID, startedAt, 0, written, 0, len(reviews), verifySummary, combined, model.ChannelSyncTypePrices)
			if shouldAdvanceSyncStateAfterReview(combined) {
				setUterAPISyncState(channel.Id, now.Unix())
			} else {
				recordUterAPISyncFailure(channel.Id, now)
			}
			if reviewErr != nil {
				failures = append(failures, reviewErr)
			}
			if verifyFailure != nil {
				failures = append(failures, verifyFailure)
			}
			continue
		}

		applied := 0
		changedModels := changedUterAPIModelNames(changes, channel.GetModels())
		// 规则变更同样必须触发重定价：只按上游报价差异重定价会让运营刚改的
		// 面板规则一直不生效。
		// 纯镜像模式下运营未配自有规则时，缺省按「官方价 × 1」直接镜像上游；
		// 已有规则与关闭镜像一律沿用原 schedule。
		mirrorSchedule, _ := UterMirrorRepriceSchedule(channel.Id, schedule)
		repriceTargets, ruleFingerprint := scheduledRepriceTargets(channel.Id, changedModels, channel.GetModels())
		applied, repriceErr := repriceChangedChannel(channel.Id, repriceTargets, mirrorSchedule)
		if repriceErr != nil {
			trackFailure("CALCULATE_PRICE", repriceErr)
			common.SysError(common.LogText("Uter-API channel %d scheduled reprice failed: %s", channel.Id, repriceErr.Error()))
			recordUterAPISyncFailure(channel.Id, now)
			RecordChannelSyncOutcome(channel.Id, providerID, startedAt, 0, written, applied, 0, verifySummary, errors.Join(repriceErr, verifyFailure), model.ChannelSyncTypePrices)
			failures = append(failures, repriceErr)
			if verifyFailure != nil {
				failures = append(failures, verifyFailure)
			}
			continue
		}
		clearUterAPISyncFailure(channel.Id)
		// 规则真正落到价格行之后才登记指纹。登记失败只记录，不阻断同步：
		// 下次同步会再全量重定价一次，结果幂等。
		if ruleFingerprint != "" {
			if saveErr := saveAppliedBatchPricingRule(channel.Id, ruleFingerprint); saveErr != nil {
				common.SysError(common.LogText("record applied pricing rule failed: channel_id=%d error=%v", channel.Id, saveErr))
			}
		}
		totalApplied += applied
		RecordChannelSyncOutcome(channel.Id, providerID, startedAt, 0, written, applied, 0, verifySummary, verifyFailure, model.ChannelSyncTypePrices)
		if verifyFailure == nil {
			setUterAPISyncState(channel.Id, now.Unix())
		} else {
			recordUterAPISyncFailure(channel.Id, now)
		}
		if verifyFailure != nil {
			trackFailure("VERIFY_PUBLISHED_RESULT", verifyFailure)
			failures = append(failures, verifyFailure)
		} else if trackErr := CompletePriceUpdateRun(run.RunID); trackErr != nil {
			failures = append(failures, trackErr)
		}
	}
	if channelID > 0 && !matched {
		return totalApplied, fmt.Errorf("channel %d is not an Uter-API channel", channelID)
	}
	return totalApplied, errors.Join(failures...)
}

// RunUterAPIUpstreamSyncForChannel forces one immediate cycle for a single
// Uter-API channel. It bypasses the cadence/backoff but never the panel rule.
func RunUterAPIUpstreamSyncForChannel(ctx context.Context, channelID int) error {
	if channelID <= 0 {
		return errors.New("channel id is required")
	}
	return runUterAPIUpstreamSync(ctx, true, channelID)
}

// RunUterAPIUpstreamSyncForChannelWithResult 与 RunUterAPIUpstreamSyncForChannel
// 同一条同步路径，额外返回本次重定价的行数，供「立即更新」如实回报结果。
func RunUterAPIUpstreamSyncForChannelWithResult(ctx context.Context, channelID int) (int, error) {
	if channelID <= 0 {
		return 0, errors.New("channel id is required")
	}
	return runUterAPIUpstreamSyncWithResult(ctx, true, channelID)
}

// RunUterAPIUpstreamSyncOnce exposes one synchronous cycle for system-task
// runners and tests. It must never be used to bypass the lock in production.
func RunUterAPIUpstreamSyncOnce(ctx context.Context) {
	_ = runUterAPIUpstreamSync(ctx, true, 0)
}
