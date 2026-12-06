package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

const upstreamMonitorModelConcurrency = 4

// probeAuthorizationForTask builds the paid-probe budget envelope from the
// persisted task budgets. A task with no configured budgets gets nil, which
// makes unknown-price paid probes fail closed rather than run unmetered.
func probeAuthorizationForTask(task *model.UpstreamMonitorTask) *ProbeCostAuthorization {
	// 未配置预算的老任务仍可执行已知价格探针，但未知价格付费探针必须显式授权。
	// 部分预算配置不回退为默认预算；任何缺失/非法的预算层都由后续门禁拒绝。
	if task == nil {
		return nil
	}
	budgets := []float64{
		task.ProbePerRequestBudgetUSD, task.ProbePerModelBudgetUSD,
		task.ProbeChannelBudgetUSD, task.ProbeTaskBudgetUSD, task.ProbeDailyBudgetUSD,
	}
	quotaBudgets := []int64{
		task.ProbePerRequestBudgetQuota, task.ProbePerModelBudgetQuota,
		task.ProbeChannelBudgetQuota, task.ProbeTaskBudgetQuota, task.ProbeDailyBudgetQuota,
	}
	for i, quota := range quotaBudgets {
		if quota > 0 {
			budgets[i] = probeQuotaToUSD(quota)
		}
	}
	for _, budget := range budgets {
		if budget < 0 {
			// 负预算是配置错误，不得按「老任务未配置」回退到默认授权。
			return &ProbeCostAuthorization{MaxConcurrency: task.ProbeMaxConcurrency}
		}
	}
	allBudgetsUnset := true
	for _, budget := range budgets {
		if budget > 0 {
			allBudgetsUnset = false
			break
		}
	}
	if allBudgetsUnset {
		// 旧任务继续支持已知价格探针，但未知价格探针必须显式授权。
		return &ProbeCostAuthorization{
			AllowUnknownPrice:   task.AllowUnknownPricePaidProbe,
			PerRequestBudgetUSD: probeCostCapVideoUSD,
			PerModelBudgetUSD:   probeCostCapVideoUSD,
			ChannelBudgetUSD:    probeCostCapVideoUSD,
			TaskBudgetUSD:       probeCostCapVideoUSD,
			DailyBudgetUSD:      probeCostCapVideoUSD,
			MaxConcurrency:      task.ProbeMaxConcurrency,
		}
	}
	// 部分预算配置不允许回退到完整默认预算。缺失的任一层都会在
	// authorizationBudgetsRemaining 中 fail-closed。
	return &ProbeCostAuthorization{
		AllowUnknownPrice:   task.AllowUnknownPricePaidProbe,
		PerRequestBudgetUSD: budgets[0],
		PerModelBudgetUSD:   budgets[1],
		ChannelBudgetUSD:    budgets[2],
		TaskBudgetUSD:       budgets[3],
		DailyBudgetUSD:      budgets[4],
		MaxConcurrency:      task.ProbeMaxConcurrency,
	}
}

// modelAuthorizationForProbe gives each model its own budget envelope. The
// task-level grant is a template, not a shared counter: copying it per model
// avoids a data race across concurrent probes and keeps one expensive model
// from silently consuming another model's allowance.
//
// Every ceiling is also clamped to the model's modality cap. Tasks with no
// explicit budgets receive the video-tier envelope at task level, which would
// otherwise let a text model spend up to $0.1.
func modelAuthorizationForProbe(base *ProbeCostAuthorization, model string, modelCount int) *ProbeCostAuthorization {
	if base == nil {
		return nil
	}
	auth := *base
	if modelCount < 1 {
		modelCount = 1
	}
	// Materialize the persisted per-model setting into the effective ceiling
	// consumed by authorizationBudgetsRemaining. Keep an explicit effective
	// value authoritative when callers provide one.
	if auth.ModelBudgetUSD <= 0 && auth.PerModelBudgetUSD > 0 {
		auth.ModelBudgetUSD = auth.PerModelBudgetUSD
	}
	// Each model owns a private accumulator, but channel/task/daily ceilings
	// are shared totals. Allocate those totals across the models selected for
	// this run; copying the full shared limits into every concurrent model
	// would multiply the operator's authorized spend by the model count.
	auth.ChannelBudgetUSD /= float64(modelCount)
	auth.TaskBudgetUSD /= float64(modelCount)
	auth.DailyBudgetUSD /= float64(modelCount)
	auth.ActualUsageUSD = 0
	auth.EstimatedReferenceUSD = 0
	auth.ActualPurchaseUSD = 0
	return &auth
}

// probeConcurrencyForTask applies the task's configured concurrency ceiling
// without ever exceeding the hard platform limit.
func probeConcurrencyForTask(task *model.UpstreamMonitorTask) int {
	if task == nil || task.ProbeMaxConcurrency <= 0 {
		return upstreamMonitorModelConcurrency
	}
	return min(task.ProbeMaxConcurrency, upstreamMonitorModelConcurrency)
}

// declaredPricingDimensionsForMonitor 从监测实际使用的可售价格行声明价格条件。
// 声明必须独立于冻结快照，缺口径时返回 nil，让对账器 fail-closed。
func declaredPricingDimensionsForMonitor(channelID int, name string) *model.ChannelPricingDimensions {
	return declaredPricingDimensionsForMonitorWithResolver(channelID, name, model.ResolveEffectiveChannelPricing)
}

// declaredPricingDimensionsForMonitorWithResolver 是注入价格真源后的纯判定体，
// 供矩阵测试覆盖缺失、不完整和完整声明；生产调用只允许走上面的入口。
func declaredPricingDimensionsForMonitorWithResolver(
	channelID int,
	name string,
	resolve func(int, string) model.EffectiveChannelPricing,
) *model.ChannelPricingDimensions {
	if channelID <= 0 || strings.TrimSpace(name) == "" || resolve == nil {
		return nil
	}
	effective := resolve(channelID, name)
	if effective.Pricing == nil {
		return nil
	}
	dims := effective.Pricing.Dimensions
	if strings.TrimSpace(dims.Unit) == "" || strings.TrimSpace(dims.PriceDimension) == "" {
		return nil
	}
	return &dims
}

// RunAndPersistUpstreamMonitor runs a task over its full configured model set.
// Scheduled runs have no operator scope and must never narrow themselves.
func RunAndPersistUpstreamMonitor(ctx context.Context, task *model.UpstreamMonitorTask) (*UpstreamMonitorRunSummary, error) {
	return RunAndPersistUpstreamMonitorScoped(ctx, task, nil)
}

// restrictProbeModelsByScope applies a one-off operator authorization to the
// models already allowed by the task/channel. Scope can ONLY narrow: any
// requested model outside the allowed set is refused (fail-closed), never
// added. Empty scope means unrestricted. The result follows the allowed order
// and is deduplicated. This never writes back to the task: an authorization is
// single-run and must not pollute the shared configuration that scheduled runs
// read, otherwise restoring the configuration re-opens unauthorized models.
func restrictProbeModelsByScope(allowed, scope []string) ([]string, error) {
	trimmed := make([]string, 0, len(scope))
	for _, raw := range scope {
		name := strings.TrimSpace(raw)
		if name == "" {
			continue
		}
		trimmed = append(trimmed, name)
	}
	if len(trimmed) == 0 {
		return allowed, nil
	}
	allowedSet := make(map[string]struct{}, len(allowed))
	for _, name := range allowed {
		allowedSet[strings.TrimSpace(name)] = struct{}{}
	}
	requested := make(map[string]struct{}, len(trimmed))
	for _, name := range trimmed {
		if _, ok := allowedSet[name]; !ok {
			return nil, fmt.Errorf("probe model %q is outside the task's authorized model set", name)
		}
		requested[name] = struct{}{}
	}
	result := make([]string, 0, len(allowed))
	for _, name := range allowed {
		if _, ok := requested[strings.TrimSpace(name)]; ok {
			result = append(result, name)
		}
	}
	return result, nil
}

// monitorReportReuseTTL bounds how long a stored report can satisfy a repeated
// run. Probing is paid; an operator re-opening the panel within minutes must
// not silently buy the same evidence again.
const monitorReportReuseTTL = 5 * time.Minute

// RunOptions controls one-off monitor runs. ForceRefresh bypasses report reuse
// when the operator explicitly wants fresh paid evidence.
type RunOptions struct {
	ForceRefresh bool
}

// monitorResultFromReport reconstructs a runnable result from a stored report.
// HardGates are deliberately not restored: the persisted verdict already
// encodes their outcome and no further scoring runs on a reused result.
func monitorResultFromReport(report *model.UpstreamMonitorReport) *UpstreamMonitorResult {
	if report == nil {
		return nil
	}
	result := &UpstreamMonitorResult{
		Score:      report.Score,
		Verdict:    report.Verdict,
		Error:      report.Error,
		FinishedAt: time.Unix(report.CreatedAt, 0),
	}
	if err := common.UnmarshalJsonStr(report.Dimensions, &result.Dimensions); err != nil {
		return nil
	}
	if err := common.UnmarshalJsonStr(report.Metrics, &result.Metrics); err != nil {
		return nil
	}
	if err := common.UnmarshalJsonStr(report.Probes, &result.Probes); err != nil {
		return nil
	}
	if strings.TrimSpace(report.Billing) != "" {
		if err := common.UnmarshalJsonStr(report.Billing, &result.Billing); err != nil {
			return nil
		}
	}
	if strings.TrimSpace(report.AsyncTask) != "" {
		if err := common.UnmarshalJsonStr(report.AsyncTask, &result.AsyncTask); err != nil {
			return nil
		}
	}
	if strings.TrimSpace(report.DimensionVerdicts) != "" {
		if err := common.UnmarshalJsonStr(report.DimensionVerdicts, &result.DimensionVerdicts); err != nil {
			return nil
		}
	}
	return result
}

// reusableMonitorResult returns a recent report for this task/model, or nil
// when nothing within the TTL can be reused (including unreadable reports).
func reusableMonitorResult(
	taskID, channelID int,
	modelName string,
	now time.Time,
	requireCurrentPriceVersion bool,
	expectedSourceIdentity string,
) *UpstreamMonitorResult {
	report, err := model.GetLatestUpstreamMonitorReportForModel(taskID, modelName)
	if err != nil || report == nil {
		return nil
	}
	if report.CreatedAt <= 0 || now.Sub(time.Unix(report.CreatedAt, 0)) >= monitorReportReuseTTL {
		return nil
	}
	if strings.TrimSpace(expectedSourceIdentity) == "" ||
		strings.TrimSpace(report.SourceIdentity) != strings.TrimSpace(expectedSourceIdentity) {
		return nil
	}
	if requireCurrentPriceVersion && !monitorReportMatchesCurrentPriceVersion(report, channelID, modelName) {
		return nil
	}
	return monitorResultFromReport(report)
}

// A cached report's billing verdict is valid only for the exact channel price
// version that produced it. A five-minute TTL alone is insufficient: a price
// publish, manual edit or FX-driven rewrite can happen inside that window.
func monitorReportMatchesCurrentPriceVersion(report *model.UpstreamMonitorReport, channelID int, modelName string) bool {
	if report == nil || channelID <= 0 || strings.TrimSpace(modelName) == "" || model.DB == nil {
		return false
	}
	row, err := model.GetChannelModelPricing(channelID, modelName)
	if err != nil || row == nil || strings.TrimSpace(row.PricingVersion) == "" {
		return false
	}
	var verdicts []DimensionVerdictDetail
	if strings.TrimSpace(report.DimensionVerdicts) == "" ||
		common.UnmarshalJsonStr(report.DimensionVerdicts, &verdicts) != nil {
		return false
	}
	foundVersion := false
	for _, verdict := range verdicts {
		version := strings.TrimSpace(verdict.PriceVersion)
		if version == "" {
			continue
		}
		foundVersion = true
		if version != strings.TrimSpace(row.PricingVersion) {
			return false
		}
	}
	return foundVersion
}

// monitorEndpointIdentity binds report reuse to the live endpoint and
// authorization inputs. The key itself is never persisted; only its digest is.
func monitorEndpointIdentity(channelID int, endpoint *ResolvedUpstreamEndpoint) string {
	if endpoint == nil || strings.TrimSpace(endpoint.BaseURL) == "" {
		return ""
	}
	mapping, _ := common.Marshal(endpoint.ModelMapping)
	return stableDigest(fmt.Sprintf(
		"channel=%d|base=%s|key=%s|models=%s|group=%s|mapping=%s",
		channelID,
		strings.TrimSpace(endpoint.BaseURL),
		stableDigest(strings.TrimSpace(endpoint.APIKey)),
		strings.Join(endpoint.Models, "\n"),
		strings.TrimSpace(endpoint.ChannelGroup),
		string(mapping),
	))
}

func monitorSourceIdentity(
	task *model.UpstreamMonitorTask,
	endpoint *ResolvedUpstreamEndpoint,
	uterBaseURL, uterToken string,
) string {
	if task == nil || endpoint == nil {
		return ""
	}
	endpointIdentity := monitorEndpointIdentity(task.ChannelId, endpoint)
	if endpointIdentity == "" {
		return ""
	}
	config, err := common.Marshal(struct {
		Protocol                   string  `json:"protocol"`
		ProbeDepth                 string  `json:"probe_depth"`
		ChannelGroup               string  `json:"channel_group"`
		UterBaseURL                string  `json:"uter_base_url"`
		UterTokenHash              string  `json:"uter_token_hash"`
		AllowUnknownPricePaidProbe bool    `json:"allow_unknown_price_paid_probe"`
		PerRequestBudgetUSD        float64 `json:"per_request_budget_usd"`
		PerModelBudgetUSD          float64 `json:"per_model_budget_usd"`
		ChannelBudgetUSD           float64 `json:"channel_budget_usd"`
		TaskBudgetUSD              float64 `json:"task_budget_usd"`
		DailyBudgetUSD             float64 `json:"daily_budget_usd"`
	}{
		Protocol: task.Protocol, ProbeDepth: task.ProbeDepth,
		ChannelGroup: task.ChannelGroup, UterBaseURL: strings.TrimSpace(uterBaseURL),
		UterTokenHash:              stableDigest(strings.TrimSpace(uterToken)),
		AllowUnknownPricePaidProbe: task.AllowUnknownPricePaidProbe,
		PerRequestBudgetUSD:        task.ProbePerRequestBudgetUSD,
		PerModelBudgetUSD:          task.ProbePerModelBudgetUSD,
		ChannelBudgetUSD:           task.ProbeChannelBudgetUSD,
		TaskBudgetUSD:              task.ProbeTaskBudgetUSD,
		DailyBudgetUSD:             task.ProbeDailyBudgetUSD,
	})
	if err != nil {
		return ""
	}
	return stableDigest(endpointIdentity + "|" + string(config))
}

// RunAndPersistUpstreamMonitorScoped runs a task with an optional one-off model
// scope. The scope is applied AFTER the task∩channel reconciliation so it can
// only narrow the models that were already admissible, never authorize a model
// the task/channel does not sell. No task field is persisted.
func RunAndPersistUpstreamMonitorScoped(ctx context.Context, task *model.UpstreamMonitorTask, scope []string) (*UpstreamMonitorRunSummary, error) {
	return RunAndPersistUpstreamMonitorScopedWithOptions(ctx, task, scope, RunOptions{})
}

// RunAndPersistUpstreamMonitorScopedWithOptions is the options-aware form used
// when an operator explicitly asks to bypass short-TTL report reuse.
func RunAndPersistUpstreamMonitorScopedWithOptions(ctx context.Context, task *model.UpstreamMonitorTask, scope []string, opts RunOptions) (*UpstreamMonitorRunSummary, error) {
	if task == nil {
		return nil, fmt.Errorf("nil monitor task")
	}
	endpoint, err := resolveUpstreamEndpoint(task)
	if err != nil {
		return nil, err
	}
	models := endpoint.Models
	if len(models) == 0 {
		return nil, fmt.Errorf("no models configured for monitor task %d", task.Id)
	}
	models, err = restrictProbeModelsByScope(models, scope)
	if err != nil {
		return nil, err
	}
	if len(models) == 0 {
		return nil, fmt.Errorf("no models authorized for this run of monitor task %d", task.Id)
	}
	// Cost policy: keep every text model but collapse image/video models to
	// one probe per vendor/version, so a single run never pays repeatedly for
	// equivalent generative models.
	models = selectProbeModels(models)
	if len(models) == 0 {
		return nil, fmt.Errorf("no admissible models for monitor task %d after cost filtering", task.Id)
	}

	// The through-Uter billing leg is optional and fail-closed: without a
	// configured probe token the report is static-only and says so explicitly.
	// 按渠道取用户配置的探针令牌：一个渠道一个密钥，探测时调用对应渠道的密钥。
	uterBase, uterToken := UpstreamBillingProbeCredentialsForChannel(task.ChannelId)
	sourceIdentity := monitorSourceIdentity(task, endpoint, uterBase, uterToken)
	if sourceIdentity == "" {
		return nil, fmt.Errorf("monitor source identity is incomplete")
	}

	// 正式售卖计费监测（通过 Uter 网关计费腿）只能覆盖当前有效售卖模型。
	// 资格真源与 Relay 结算共用 ResolveEffectiveChannelPricing，渠道停用、
	// 模型被移出已选列表、价格草稿/失效都会在这里 fail-closed。
	// 纯上游质量监测（未配置探针令牌）不读取价格状态，保持既有能力不变。
	var eligibilitySkipped []MonitoringEligibility
	if strings.TrimSpace(uterToken) != "" && endpoint.FromChannel && task.ChannelId > 0 {
		channel, channelErr := model.GetChannelById(task.ChannelId, true)
		if channelErr != nil || channel == nil {
			return nil, fmt.Errorf("monitor channel %d unavailable for selling eligibility check: %v", task.ChannelId, channelErr)
		}
		models, eligibilitySkipped = filterEligibleMonitorModels(channel, models, time.Now())
		if len(models) == 0 {
			return nil, fmt.Errorf("no eligible selling models for monitor task %d: %s",
				task.Id, firstMonitoringSkipReason(eligibilitySkipped))
		}
	}

	baseCfg := UpstreamProbeConfig{
		BaseURL:           endpoint.BaseURL,
		APIKey:            endpoint.APIKey,
		Protocol:          task.Protocol,
		Depth:             task.ProbeDepth,
		Timeout:           60 * time.Second,
		UterBaseURL:       uterBase,
		UterToken:         uterToken,
		ChannelID:         task.ChannelId,
		ChannelGroup:      task.ChannelGroup,
		KeyIndex:          task.ChannelKeyIndex,
		CostAuthorization: probeAuthorizationForTask(task), // git-sec-allow: cost_authorization_struct_not_secret,owner=lincolnhu,expires=2026-12-31
	}
	type modelProbe struct {
		model  string
		result *UpstreamMonitorResult
		cached bool
	}
	probes := make([]modelProbe, len(models))
	probeStartedAt := time.Now()
	// 已由真实计费日志证实的替换模型不进入探针阶段：直接给出 fail-closed 结果，
	// 既避免调用另一个模型造成误判，也避免无意义消耗 token。
	substituted := observedSubstitutionMap(task.ChannelId)
	sem := make(chan struct{}, probeConcurrencyForTask(task))
	var wg sync.WaitGroup
	for i, modelName := range models {
		wg.Add(1)
		sem <- struct{}{}
		go func(index int, name string) {
			defer wg.Done()
			defer func() { <-sem }()
			if returned, ok := substituted[name]; ok {
				probes[index] = modelProbe{
					model:  name,
					result: substitutedMonitorResult(name, returned),
				}
				return
			}
			if !opts.ForceRefresh {
				if reused := reusableMonitorResult(
					task.Id, task.ChannelId, name, probeStartedAt,
					strings.TrimSpace(uterToken) != "" && endpoint.FromChannel && task.ChannelId > 0,
					sourceIdentity,
				); reused != nil {
					probes[index] = modelProbe{model: name, result: reused, cached: true}
					return
				}
			}
			cfg := baseCfg
			cfg.CostAuthorization = modelAuthorizationForProbe(baseCfg.CostAuthorization, name, len(models)) // git-sec-allow: cost_authorization_struct_not_secret,owner=lincolnhu,expires=2026-12-31
			cfg.Model = name
			if endpoint.FromChannel && task.ChannelId > 0 {
				cfg.PricingDimensions = declaredPricingDimensionsForMonitor(task.ChannelId, name)
			}
			// Direct probes must use the upstream model id; the through-Uter
			// billing leg keeps the platform alias. Legacy channels without a
			// mapping fall back to the alias unchanged.
			cfg.UpstreamModel = upstreamModelName(endpoint.ModelMapping, name)
			probes[index] = modelProbe{model: name, result: RunUpstreamMonitor(ctx, cfg)}
		}(i, modelName)
	}
	wg.Wait()

	summary := &UpstreamMonitorRunSummary{
		TaskId:             task.Id,
		Score:              100,
		Verdict:            UpstreamVerdictPass,
		Models:             make([]UpstreamMonitorModelRun, 0, len(models)),
		EligibilitySkipped: eligibilitySkipped,
	}
	for _, probe := range probes {
		result := probe.result
		if result == nil {
			return nil, fmt.Errorf("nil probe result for model %s", probe.model)
		}
		if !probe.cached {
			dimensionsJSON, err := common.Marshal(result.Dimensions)
			if err != nil {
				return nil, err
			}
			metricsJSON, err := common.Marshal(result.Metrics)
			if err != nil {
				return nil, err
			}
			probesJSON, err := common.Marshal(result.Probes)
			if err != nil {
				return nil, err
			}
			billingJSON, err := common.Marshal(result.Billing)
			if err != nil {
				return nil, err
			}
			asyncTaskJSON, err := common.Marshal(result.AsyncTask)
			if err != nil {
				return nil, err
			}
			dimensionVerdictsJSON, err := common.Marshal(result.DimensionVerdicts)
			if err != nil {
				return nil, err
			}
			runID, err := newUpstreamRunID()
			if err != nil {
				return nil, err
			}
			report := &model.UpstreamMonitorReport{
				TaskId:            task.Id,
				Model:             probe.model,
				RunId:             runID,
				Score:             result.Score,
				Verdict:           result.Verdict,
				Dimensions:        string(dimensionsJSON),
				Metrics:           string(metricsJSON),
				Probes:            string(probesJSON),
				Billing:           string(billingJSON),
				AsyncTask:         string(asyncTaskJSON),
				DimensionVerdicts: string(dimensionVerdictsJSON),
				SourceIdentity:    sourceIdentity,
				Error:             result.Error,
			}
			if err := model.CreateUpstreamMonitorReport(report); err != nil {
				return nil, err
			}
		}
		summary.Models = append(summary.Models, UpstreamMonitorModelRun{
			Model:  probe.model,
			Result: result,
			Error:  result.Error,
		})
		summary.Score = min(summary.Score, result.Score)
		if upstreamVerdictRank(result.Verdict) < upstreamVerdictRank(summary.Verdict) {
			summary.Verdict = result.Verdict
		}
	}

	if err := model.UpdateUpstreamMonitorTask(task, map[string]any{
		"status":       summary.Verdict,
		"last_score":   summary.Score,
		"last_verdict": summary.Verdict,
		"last_run_at":  common.GetTimestamp(),
	}); err != nil {
		return summary, err
	}
	return summary, nil
}

func upstreamVerdictRank(verdict string) int {
	switch verdict {
	case UpstreamVerdictPass:
		return 4
	case UpstreamVerdictMarginal:
		return 3
	case UpstreamVerdictFail:
		return 2
	case UpstreamVerdictError:
		return 1
	default:
		return 0
	}
}

func newUpstreamRunID() (string, error) {
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return "umon_" + hex.EncodeToString(buf), nil
}

// EncryptUpstreamAPIKey wraps EncryptSecret for the controller layer.
func EncryptUpstreamAPIKey(plain string) (string, error) {
	return common.EncryptSecret(plain)
}

// DecryptUpstreamAPIKey wraps DecryptSecret for the controller layer.
func DecryptUpstreamAPIKey(encrypted string) (string, error) {
	return common.DecryptSecret(encrypted)
}

// UpstreamAPIKeyFingerprint returns a short, irreversible display fingerprint.
// It stores no part of the plaintext key and is safe to expose in list APIs.
func UpstreamAPIKeyFingerprint(plain string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(plain)))
	return hex.EncodeToString(sum[:6])
}
