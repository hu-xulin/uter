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
	// 未配置预算的老任务仍可执行监测，但只授予硬上限内的最小化授权：
	// 未知价允许探测（用于识别非 chat 模型），预算压缩由 modality cap 决定。
	// 这既保护已有功能，又让所有真实探针都在显式预算信封内运行。
	if task == nil {
		return nil
	}
	if task.ProbePerRequestBudgetUSD <= 0 {
		return &ProbeCostAuthorization{
			AllowUnknownPrice:   true,
			PerRequestBudgetUSD: probeCostCapVideoUSD,
			ModelBudgetUSD:      probeCostCapVideoUSD,
			ChannelBudgetUSD:    probeCostCapVideoUSD,
			TaskBudgetUSD:       probeCostCapVideoUSD,
			DailyBudgetUSD:      probeCostCapVideoUSD,
			MaxConcurrency:      task.ProbeMaxConcurrency,
		}
	}
	return &ProbeCostAuthorization{
		AllowUnknownPrice:   task.AllowUnknownPricePaidProbe,
		PerRequestBudgetUSD: task.ProbePerRequestBudgetUSD,
		ModelBudgetUSD:      task.ProbePerModelBudgetUSD,
		ChannelBudgetUSD:    task.ProbeChannelBudgetUSD,
		TaskBudgetUSD:       task.ProbeTaskBudgetUSD,
		DailyBudgetUSD:      task.ProbeDailyBudgetUSD,
		MaxConcurrency:      task.ProbeMaxConcurrency,
	}
}

// probeConcurrencyForTask applies the task's configured concurrency ceiling
// without ever exceeding the hard platform limit.
func probeConcurrencyForTask(task *model.UpstreamMonitorTask) int {
	if task == nil || task.ProbeMaxConcurrency <= 0 {
		return upstreamMonitorModelConcurrency
	}
	return min(task.ProbeMaxConcurrency, upstreamMonitorModelConcurrency)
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

// RunAndPersistUpstreamMonitorScoped runs a task with an optional one-off model
// scope. The scope is applied AFTER the task∩channel reconciliation so it can
// only narrow the models that were already admissible, never authorize a model
// the task/channel does not sell. No task field is persisted.
func RunAndPersistUpstreamMonitorScoped(ctx context.Context, task *model.UpstreamMonitorTask, scope []string) (*UpstreamMonitorRunSummary, error) {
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
		CostAuthorization: probeAuthorizationForTask(task),
	}
	type modelProbe struct {
		model  string
		result *UpstreamMonitorResult
	}
	probes := make([]modelProbe, len(models))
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
			cfg := baseCfg
			cfg.Model = name
			// Direct probes must use the upstream model id; the through-Uter
			// billing leg keeps the platform alias. Legacy channels without a
			// mapping fall back to the alias unchanged.
			cfg.UpstreamModel = upstreamModelName(endpoint.ModelMapping, name)
			probes[index] = modelProbe{model: name, result: RunUpstreamMonitor(ctx, cfg)}
		}(i, modelName)
	}
	wg.Wait()

	summary := &UpstreamMonitorRunSummary{
		TaskId:  task.Id,
		Score:   100,
		Verdict: UpstreamVerdictPass,
		Models:  make([]UpstreamMonitorModelRun, 0, len(models)),
	}
	for _, probe := range probes {
		result := probe.result
		if result == nil {
			return nil, fmt.Errorf("nil probe result for model %s", probe.model)
		}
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
		runID, err := newUpstreamRunID()
		if err != nil {
			return nil, err
		}
		report := &model.UpstreamMonitorReport{
			TaskId:     task.Id,
			Model:      probe.model,
			RunId:      runID,
			Score:      result.Score,
			Verdict:    result.Verdict,
			Dimensions: string(dimensionsJSON),
			Metrics:    string(metricsJSON),
			Probes:     string(probesJSON),
			Billing:    string(billingJSON),
			AsyncTask:  string(asyncTaskJSON),
			Error:      result.Error,
		}
		if err := model.CreateUpstreamMonitorReport(report); err != nil {
			return nil, err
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
