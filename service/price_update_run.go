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
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
)

// priceUpdateRunActor 是自动更新运行阶段变更的唯一系统身份。
// 所有由调度器产生的状态迁移都记录这个身份，人工恢复使用操作者本人身份。
const priceUpdateRunActor = "price-update-scheduler"

type priceUpdateRunContextKey struct{}

// withPriceUpdateRunID carries the exact durable run identity through provider
// sync kernels without changing their public method signatures.
func withPriceUpdateRunID(ctx context.Context, runID string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if strings.TrimSpace(runID) == "" {
		return ctx
	}
	return context.WithValue(ctx, priceUpdateRunContextKey{}, strings.TrimSpace(runID))
}

func priceUpdateRunIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	runID, _ := ctx.Value(priceUpdateRunContextKey{}).(string)
	return strings.TrimSpace(runID)
}

var (
	ErrPriceUpdateRunConfigDrift = errors.New("price update run config drift: run invalidated")
	ErrPriceUpdateRunAborted     = errors.New("price update run aborted before publish")
)

// CollectPriceUpdateSnapshot 从现有真源收集一次运行的配置版本，不读取或缓存价格数据。
// 每个版本都来自唯一真源：模型集合=渠道已选模型、账号=渠道 keys 摘要（不含明文）、
// 规则=batchPricingRuleFingerprint、汇率=billing_exchange_rates 版本、维度=渠道价格行摘要。
func CollectPriceUpdateSnapshot(channel *model.Channel) (model.PriceUpdateSnapshot, error) {
	snapshot := model.PriceUpdateSnapshot{}
	if channel == nil {
		return snapshot, errors.New("channel is required for price update snapshot")
	}
	snapshot.ChannelID = channel.Id

	models := append([]string(nil), channel.GetModels()...)
	sort.Strings(models)
	snapshot.ModelScopeVersion = stableDigest(strings.Join(models, "\n"))

	// 账号身份只记录摘要，绝不把 Key 明文写进 run/snapshot/日志。
	keys := append([]string(nil), channel.GetKeys()...)
	if constant.IsUterAPIChannelType(channel.Type) ||
		constant.IsUterClaudeChannelType(channel.Type) ||
		constant.IsUterGPTChannelType(channel.Type) {
		// Routing only uses enabled keys from this channel's own credential group. Hashing the full key list
		// would miss a health/disable transition that changes the authorized
		// account set without changing the underlying secret values.
		keys = enabledUterAPIKeys(channel)
	}
	sort.Strings(keys)
	keyAuthorization, _ := common.Marshal(struct {
		IsMultiKey bool        `json:"is_multi_key"`
		Statuses   map[int]int `json:"statuses"`
	}{
		IsMultiKey: channel.ChannelInfo.IsMultiKey,
		Statuses:   channel.ChannelInfo.MultiKeyStatusList,
	})
	snapshot.ChannelAccountVersion = stableDigest(fmt.Sprintf("%s|%d|%s|%s",
		channel.GetBaseURL(), len(keys), strings.Join(keys, "\n"), string(keyAuthorization)))

	schedule, _ := ResolveChannelPricingSnapshot(channel.Id)
	snapshot.ModelSelectionMode = normalizeChannelModelListMode(schedule.ModelListMode)
	if snapshot.ModelSelectionMode == "" {
		snapshot.ModelSelectionMode = modelPriceRunSelectionManual
	}

	if options := ScheduledBatchPricingOptions(channel.Id, models, schedule); options.Basis != "" || options.Mode != "" {
		ruleVersion, err := batchPricingRuleFingerprint(channel.Id, options)
		if err != nil {
			return snapshot, fmt.Errorf("pricing rule fingerprint: %w", err)
		}
		snapshot.PricingRuleVersion = ruleVersion
	}

	// A channel can contain multiple models/dimensions whose source quotes use
	// different currencies. Resolving one channel-level currency (historically
	// hard-coded to USD) silently reduced every FX snapshot to identity:USD.
	//
	// The FX identity must change on an FX source update and ONLY on an FX
	// source update. It is a digest of the persisted rate values A/B
	// (USDExchangeRate / Price), which SyncExchangeRateOnce writes only when
	// the fetched rate actually changes and which are shared across instances
	// through the option table.
	//
	// Do NOT use the local FX dimension or the global pricing epoch here:
	// InvalidatePricingCache() bumps ALL eight dimensions (including FX) after
	// every price-row write, so a sync would invalidate its own frozen run at
	// publish time with "config drift: exchange_rate". Price writes are already
	// represented by the quote/expression dimensions and the run's before/after
	// price set.
	//
	// Do NOT use USDExchangeRateUpdatedAt: it is refreshed on EVERY successful
	// sync tick even when the rate is unchanged.
	fxOptions := fmt.Sprintf("A=%s|B=%s",
		common.GetOption("USDExchangeRate"),
		common.GetOption("Price"),
	)
	snapshot.ExchangeRateVersion = stableDigest(fxOptions)

	snapshot.OfficialPricePolicyVersion = officialPolicyVersion()
	snapshot.ChannelPricePolicyVersion = channelPricePolicyVersion(channel)
	snapshot.BillingDimensionsVersion = stableDigest(fmt.Sprintf("%s|%s",
		normalizeChannelModelListMode(schedule.ModelListMode), strings.Join(models, "\n")))
	snapshot.StartedAt = time.Now().Unix()
	return snapshot.FrozenWithHash(), nil
}

const modelPriceRunSelectionManual = "manual"

// ResolveChannelPricingSnapshot 是 GetChannelPricingSchedule 的别名，
// 用明确名字表达"快照收集使用真实调度配置"，不创建第二套配置源。
func ResolveChannelPricingSnapshot(channelID int) (ChannelPricingSchedule, bool) {
	return GetChannelPricingSchedule(channelID)
}

func stableDigest(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func officialPolicyVersion() string {
	// 官方价来源策略以已注册来源集合为版本，复用唯一的来源注册表，
	// 禁止在快照里另造一份来源清单。
	keys := make([]string, 0, len(vendorOfficialSources)+len(aggregatedPricingSources))
	for _, source := range vendorOfficialSources {
		keys = append(keys, "vendor:"+source.id)
	}
	for _, source := range aggregatedPricingSources {
		keys = append(keys, "aggregated:"+source.id)
	}
	sort.Strings(keys)
	return stableDigest(strings.Join(keys, "\n"))
}

func channelPricePolicyVersion(channel *model.Channel) string {
	if channel == nil {
		return ""
	}
	parts := []string{
		fmt.Sprintf("type=%d", channel.Type),
		"base=" + channel.GetBaseURL(),
		"model_mapping=" + channel.GetModelMapping(),
	}
	switch channel.Type {
	case constant.ChannelTypeUterAPI, constant.ChannelTypeUterClaude, constant.ChannelTypeUterGPT:
		parts = append(parts, "upstream_billing_group="+GetGenericUpstreamBillingGroup(channel.Id))
	case constant.ChannelTypeUterRoute:
		parts = append(parts, "upstream_discount_group="+GetUterRouteDiscountGroup(channel.Id))
	}
	return stableDigest(strings.Join(parts, "\n"))
}

// StartPriceUpdateRun 创建一次自动更新运行并立即推进到 RUNNING。
func StartPriceUpdateRun(channel *model.Channel, taskID, triggerReason string) (*model.PriceUpdateRun, error) {
	if channel == nil {
		return nil, errors.New("channel is required to start a price update run")
	}
	// 尚未迁移 price_update_runs 的旧环境：没有 run 追踪能力，按旧调用路径继续，
	// 由调用方以空 runID 表示"无追踪"，绝不伪造状态。
	if model.DB == nil || !model.DB.Migrator().HasTable(&model.PriceUpdateRun{}) {
		return &model.PriceUpdateRun{}, nil
	}
	snapshot, err := CollectPriceUpdateSnapshot(channel)
	if err != nil {
		return nil, err
	}
	runID, err := newPriceUpdateRunID(channel.Id, snapshot.StartedAt, taskID)
	if err != nil {
		return nil, err
	}
	// The persisted run and its frozen snapshot must share the same identity.
	snapshot.RunID = runID
	raw, err := common.Marshal(snapshot)
	if err != nil {
		return nil, err
	}
	run := model.PriceUpdateRun{
		RunID:         runID,
		ChannelID:     channel.Id,
		TaskID:        taskID,
		Status:        model.RunPending,
		TriggeredBy:   priceUpdateRunActor,
		TriggerReason: triggerReason,
		SnapshotJSON:  string(raw),
		ConfigHash:    snapshot.ConfigHash,
	}
	if err := model.CreatePriceUpdateRun(model.DB, run); err != nil {
		return nil, err
	}
	if err := model.TransitionPriceUpdateRun(model.DB, runID, model.RunPending, model.RunRunning, priceUpdateRunActor, nil); err != nil {
		return nil, err
	}
	run.Status = model.RunRunning
	return &run, nil
}

// newPriceUpdateRunID adds cryptographic uniqueness to the channel/time/task
// identity. Scheduled and manual triggers can legitimately start the same
// channel/task within one second, so a seconds-only identifier is insufficient.
func newPriceUpdateRunID(channelID int, startedAt int64, taskID string) (string, error) {
	if channelID <= 0 {
		return "", errors.New("channel id is required for price update run id")
	}
	var nonce [8]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return "", fmt.Errorf("generate price update run id entropy: %w", err)
	}
	return fmt.Sprintf("pur-%d-%d-%s-%s", channelID, startedAt, stableDigest(taskID)[:12], hex.EncodeToString(nonce[:])), nil
}

// AdvancePriceUpdateRun 推进一次运行状态，失败时 fail-closed。
func AdvancePriceUpdateRun(runID string, from, to model.PriceUpdateRunStatus, extra map[string]any) error {
	if strings.TrimSpace(runID) == "" {
		return nil // 无 run 的旧调用路径保持原行为，不做伪状态追踪
	}
	return model.TransitionPriceUpdateRun(model.DB, runID, from, to, priceUpdateRunActor, extra)
}

func currentPriceUpdateRunStatus(runID string) (model.PriceUpdateRunStatus, error) {
	if strings.TrimSpace(runID) == "" {
		return "", nil
	}
	run, err := model.GetPriceUpdateRun(model.DB, runID)
	if err != nil {
		return "", err
	}
	if run == nil {
		return "", nil
	}
	return run.Status, nil
}

// BeginPriceUpdateRun only freezes the input snapshot and creates RUNNING.
// FETCHED / VALIDATED / CHANGE_DETECTED are written at the publish boundary,
// after the source data and candidate have actually been fetched and checked.
func BeginPriceUpdateRun(channel *model.Channel, taskID, triggerReason string) (*model.PriceUpdateRun, error) {
	return StartPriceUpdateRun(channel, taskID, triggerReason)
}

// MarkPriceUpdatePublished 在唯一发布入口成功后推进到 PUBLISHED，
// 重复调用幂等；非法阶段返回错误，禁止跳过发布阶段直接标完成。
func MarkPriceUpdatePublished(runID string) error {
	status, err := currentPriceUpdateRunStatus(runID)
	if err != nil || status == "" {
		return err
	}
	switch status {
	case model.RunChangeDetected:
		if err := AdvancePriceUpdateRun(runID, status, model.RunPublishing, nil); err != nil {
			return err
		}
		return AdvancePriceUpdateRun(runID, model.RunPublishing, model.RunPublished, nil)
	case model.RunPublishing:
		return AdvancePriceUpdateRun(runID, status, model.RunPublished, nil)
	case model.RunPublished:
		return nil
	default:
		return fmt.Errorf("%w: cannot publish from %s", model.ErrPriceUpdateRunInvalidState, status)
	}
}

// CompletePriceUpdateRun 把已发布运行推进到终态 COMPLETED。
func CompletePriceUpdateRun(runID string) error {
	status, err := currentPriceUpdateRunStatus(runID)
	if err != nil || status == "" {
		return err
	}
	switch status {
	case model.RunPublished:
		return AdvancePriceUpdateRun(runID, status, model.RunCompleted, nil)
	case model.RunCompleted, model.RunPartiallyCompleted:
		return nil
	default:
		return fmt.Errorf("%w: cannot complete from %s", model.ErrPriceUpdateRunInvalidState, status)
	}
}

// MarkPriceUpdateRunFailure 把失败写入死信字段。发布前失败落 FAILED/BLOCKED；
// 发布后的售价/验证失败落 PARTIALLY_COMPLETED，禁止倒退已发布版本状态。
func MarkPriceUpdateRunFailure(runID, stage string, cause error) error {
	if cause == nil {
		return nil
	}
	status, err := currentPriceUpdateRunStatus(runID)
	if err != nil || status == "" {
		return err
	}
	switch status {
	case model.RunCompleted, model.RunPartiallyCompleted, model.RunFailed,
		model.RunBlocked, model.RunCancelled, model.RunInvalidated:
		return nil
	case model.RunPublished:
		return model.TransitionPriceUpdateRun(model.DB, runID, status, model.RunPartiallyCompleted, priceUpdateRunActor, map[string]any{
			"failed_stage":    stage,
			"error_code":      string(ClassifyPriceUpdateError(cause)),
			"error_message":   cause.Error(),
			"last_attempt_at": time.Now().Unix(),
			"recovery_action": "MANUAL_REVIEW",
		})
	default:
		return recordPriceUpdateFailure(runID, status, stage, cause, 1)
	}
}

// MarkPriceUpdateRunAwaitingApproval 只在发布前审批门使用。
func MarkPriceUpdateRunAwaitingApproval(runID string) error {
	status, err := currentPriceUpdateRunStatus(runID)
	if err != nil || status == "" {
		return err
	}
	switch status {
	case model.RunRunning:
		// Approval is requested only after the caller has fetched and validated
		// its candidate. Record those completed stages at this boundary.
		for _, step := range []struct {
			from model.PriceUpdateRunStatus
			to   model.PriceUpdateRunStatus
		}{
			{model.RunRunning, model.RunFetched},
			{model.RunFetched, model.RunValidated},
			{model.RunValidated, model.RunChangeDetected},
		} {
			if err := AdvancePriceUpdateRun(runID, step.from, step.to, nil); err != nil {
				return err
			}
		}
		return AdvancePriceUpdateRun(runID, model.RunChangeDetected, model.RunAwaitingApproval, nil)
	case model.RunChangeDetected:
		return AdvancePriceUpdateRun(runID, status, model.RunAwaitingApproval, nil)
	case model.RunAwaitingApproval:
		return nil
	default:
		return fmt.Errorf("%w: cannot wait for approval from %s", model.ErrPriceUpdateRunInvalidState, status)
	}
}

// GuardRunSnapshotBeforePublish 在发布前比较冻结快照与当前配置。
// 漂移时把 run 迁移到 INVALIDATED（CONFIG_SNAPSHOT_CHANGED）并返回阻断错误，
// 禁止用新配置继续发布旧任务结果。channel 为 nil 时由 run.ChannelID 从库内读取当前渠道，
// 保证门禁不依赖调用方传入可能过期的渠道对象。
func GuardRunSnapshotBeforePublish(runID string, channel *model.Channel) error {
	if strings.TrimSpace(runID) == "" {
		return nil
	}
	run, err := model.GetPriceUpdateRun(model.DB, runID)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrPriceUpdateRunAborted, err)
	}
	if channel == nil {
		// 快照的 ChannelAccountVersion 依赖渠道 Key 摘要；selectAll=false 会
		// Omit("key")，导致每次发布都被误判成 channel_account 漂移。
		// 价格版本提交由 relay 与 channel_settings 两个 id 空间共用；
		// 这里必须按 id 空间解析，否则设置页渠道（>=ChannelSettingIDBase）
		// 会被当成 relay id 查询并报 record not found，导致整个发布被阻断。
		channel, err = model.GetChannelByIDForPricing(run.ChannelID, true)
		if err != nil || channel == nil {
			return fmt.Errorf("%w: load channel %d: %v", ErrPriceUpdateRunAborted, run.ChannelID, err)
		}
	}
	frozen, err := run.DecodeSnapshot()
	if err != nil {
		return fmt.Errorf("%w: %v", ErrPriceUpdateRunAborted, err)
	}
	current, err := CollectPriceUpdateSnapshot(channel)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrPriceUpdateRunAborted, err)
	}
	if drift := model.SnapshotDrift(frozen, current); len(drift) > 0 {
		if transitionErr := model.TransitionPriceUpdateRun(model.DB, runID, run.Status, model.RunInvalidated, priceUpdateRunActor, map[string]any{
			"failed_stage":    "CHECK_POLICY",
			"error_code":      model.PriceUpdateRunInvalidationReasonConfigChanged,
			"error_message":   fmt.Sprintf("config drift: %s", strings.Join(drift, ",")),
			"recovery_action": "RECREATE_RUN",
		}); transitionErr != nil && !errors.Is(transitionErr, model.ErrPriceUpdateRunInvalidState) {
			return transitionErr
		}
		return fmt.Errorf("%w: %s", ErrPriceUpdateRunConfigDrift, strings.Join(drift, ","))
	}
	return nil
}

// GuardActiveRunBeforeAutomaticPublish 是 CommitAutomaticPricingVersion 的发布前门禁。
// 它覆盖所有四条同步路径共用的唯一发布入口：渠道存在活跃 run 时必须通过快照校验，
// 且 run 必须处于允许发布的阶段（CHANGE_DETECTED / AWAITING_APPROVAL / PUBLISHING）。
// 没有活跃 run 的旧调用路径保持原行为，不伪造运行状态。
func GuardActiveRunBeforeAutomaticPublish(channelID int) error {
	if model.DB == nil {
		return nil
	}
	// 旧数据库/测试夹具尚未迁移 price_update_runs 表时，没有可追踪的 run，
	// 按旧调用路径放行；表存在但查询失败仍 fail-closed。
	if !model.DB.Migrator().HasTable(&model.PriceUpdateRun{}) {
		return nil
	}
	run, err := model.LatestActivePriceUpdateRun(model.DB, channelID)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrPriceUpdateRunAborted, err)
	}
	if run == nil {
		return nil
	}
	if err := GuardRunSnapshotBeforePublish(run.RunID, nil); err != nil {
		return err
	}
	switch run.Status {
	case model.RunRunning:
		// The unique commit boundary is reached only after the caller has
		// fetched its source and built the candidate/check set. Record the real
		// lifecycle here instead of pre-marking these stages at task start.
		steps := []struct {
			from model.PriceUpdateRunStatus
			to   model.PriceUpdateRunStatus
		}{
			{model.RunRunning, model.RunFetched},
			{model.RunFetched, model.RunValidated},
			{model.RunValidated, model.RunChangeDetected},
		}
		for _, step := range steps {
			if err := AdvancePriceUpdateRun(run.RunID, step.from, step.to, nil); err != nil {
				return fmt.Errorf("%w: advance run %s to %s: %v", ErrPriceUpdateRunAborted, run.RunID, step.to, err)
			}
		}
	case model.RunChangeDetected, model.RunAwaitingApproval, model.RunPublishing:
	default:
		return fmt.Errorf("%w: run %s in stage %s", ErrPriceUpdateRunAborted, run.RunID, run.Status)
	}
	return nil
}
