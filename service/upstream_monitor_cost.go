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
	"math"
	"regexp"
	"sort"
	"strings"
)

// Probe cost ceilings (USD) for a single model in a single monitor run.
// Monitoring is an opt-in, low-cost health check, never a benchmark: each
// probe must stay inside these caps so an unattended or repeated run cannot
// turn into a billing event. Text is chat-token metered; image/video task
// models are per-call metered and are additionally de-duplicated by
// vendor/version before probing.
const (
	probeCostCapTextUSD  = 0.001
	probeCostCapImageUSD = 0.01
	probeCostCapVideoUSD = 0.1
)

// probeModality classifies a model into the billing class that decides its
// cost ceiling. Classification is name-based and deliberately conservative:
// video/audio markers win over image, and a task-model marker wins over a
// plain chat model. Unknown models are treated as text (the cheapest cap).
type probeModality int

const (
	probeModalityText probeModality = iota
	probeModalityImage
	probeModalityVideo
)

var (
	probeVideoMarkers = []string{"video", "seedance", "kling", "sora", "wan2", "wan3"}
	probeImageMarkers = []string{"image", "dall-e", "flux", "stable-diffusion", "z-image"}
	probeAudioMarkers = []string{"tts", "speech", "music", "audio", "asr"}
)

func classifyProbeModality(model string) probeModality {
	lower := strings.ToLower(strings.TrimSpace(model))
	for _, marker := range probeVideoMarkers {
		if strings.Contains(lower, marker) {
			return probeModalityVideo
		}
	}
	for _, marker := range probeAudioMarkers {
		if strings.Contains(lower, marker) {
			// Audio task calls are per-call like images; use the image cap.
			return probeModalityImage
		}
	}
	for _, marker := range probeImageMarkers {
		if strings.Contains(lower, marker) {
			return probeModalityImage
		}
	}
	return probeModalityText
}

func probeCostCapUSD(modality probeModality) float64 {
	switch modality {
	case probeModalityVideo:
		return probeCostCapVideoUSD
	case probeModalityImage:
		return probeCostCapImageUSD
	default:
		return probeCostCapTextUSD
	}
}

// monitorProbeReference resolves a model's already-warmed official price. The
// indirection keeps the budget clamp testable without touching the live cache.
var monitorProbeReference = snapshotMonitorProbeReference

type monitorProbePrice struct {
	inputUSDPerToken  float64
	outputUSDPerToken float64
	perCallUSD        float64
}

// monitorProbeDateSuffixRE strips dated checkpoints (e.g. -2026-04-25, -0813)
// so a versioned alias can reuse its base model's official reference.
var monitorProbeDateSuffixRE = regexp.MustCompile(`-(?:20\d{2}-\d{2}-\d{2}|\d{4,})$`)

func monitorProbeReferenceCandidates(model string) []string {
	lower := strings.ToLower(strings.TrimSpace(model))
	if lower == "" {
		return nil
	}
	seen := map[string]struct{}{}
	candidates := make([]string, 0, 4)
	add := func(value string) {
		value = strings.TrimSpace(strings.ToLower(value))
		if value == "" {
			return
		}
		if _, ok := seen[value]; ok {
			return
		}
		seen[value] = struct{}{}
		candidates = append(candidates, value)
	}
	add(lower)
	if idx := strings.LastIndex(lower, "/"); idx >= 0 {
		add(lower[idx+1:])
	}
	for _, prefix := range []string{"cmaas-", "aliyun-", "openrouter/"} {
		if strings.HasPrefix(lower, prefix) {
			add(strings.TrimPrefix(lower, prefix))
		}
	}
	// Strip dated checkpoints from every candidate, including prefixed ones.
	for _, candidate := range append([]string(nil), candidates...) {
		add(monitorProbeDateSuffixRE.ReplaceAllString(candidate, ""))
	}
	return candidates
}

// snapshotMonitorProbeReference reads vendor prices first, then the Models.dev /
// LiteLLM aggregate, matching the global official-price priority. It is a
// snapshot-only read: a cold cache means "unknown price", never a network call.
func snapshotMonitorProbeReference(model string) map[string]float64 {
	vendor := snapshotOfficialReferences(vendorOfficialSources, vendorOfficialCache)
	aggregate := snapshotOfficialReferences(aggregatedPricingSources, aggregatedOfficialCache)
	for _, candidate := range monitorProbeReferenceCandidates(model) {
		for _, refs := range []map[string]map[string]float64{vendor, aggregate} {
			if entry, ok := refs[candidate]; ok && len(entry) > 0 {
				return entry
			}
		}
	}
	return nil
}

func monitorProbePriceForModel(model string) (monitorProbePrice, bool) {
	entry := monitorProbeReference(model)
	if len(entry) == 0 {
		return monitorProbePrice{}, false
	}
	// model_ratio is USD per 1M input tokens divided by two; completion_ratio
	// is the output/input multiple from the same official pricing source.
	inputRatio := entry["model_ratio"]
	if inputRatio <= 0 {
		return monitorProbePrice{}, false
	}
	completionRatio := entry["completion_ratio"]
	if completionRatio <= 0 {
		completionRatio = 1
	}
	inputPerMillion := inputRatio * 2
	outputPerMillion := inputPerMillion * completionRatio
	return monitorProbePrice{
		inputUSDPerToken:  inputPerMillion / 1_000_000,
		outputUSDPerToken: outputPerMillion / 1_000_000,
		perCallUSD:        entry["model_price"],
	}, true
}

func probeExpectedCalls(depth string) int {
	if depth == UpstreamDepthFull {
		return 13
	}
	return 3
}

// probePromptBudget caps one probe's completion budget so the whole run stays
// inside the per-model USD ceiling. It returns false only when the price is
// known and even the prompt alone cannot fit; an unknown price keeps the
// existing minimal fixed budgets instead of blocking every monitor.
func probePromptBudget(cfg UpstreamProbeConfig, prompt string, requested int) (int, bool) {
	if requested < 0 {
		return 0, false
	}
	price, known := monitorProbePriceForModel(cfg.Model)
	if !known {
		return requested, true
	}
	modalityCap := probeCostCapUSD(classifyProbeModality(cfg.Model))
	if price.perCallUSD > 0 && price.perCallUSD > modalityCap {
		return 0, false
	}
	perCallCap := modalityCap / float64(probeExpectedCalls(cfg.Depth))
	inputCost := float64(upstreamEstimateTokens(prompt)) * price.inputUSDPerToken
	if inputCost >= perCallCap {
		return 0, false
	}
	maxByCost := int(math.Floor((perCallCap - inputCost) / price.outputUSDPerToken))
	if maxByCost < 1 {
		return 0, false
	}
	if requested == 0 {
		return 0, true
	}
	return min(requested, maxByCost), true
}

func probePromptText(messages []upstreamMsg) string {
	for _, message := range messages {
		if message.Role == "user" {
			return message.Content
		}
	}
	if len(messages) > 0 {
		return messages[len(messages)-1].Content
	}
	return ""
}

func probeMaxTokensFromAny(value any) int {
	switch typed := value.(type) {
	case int:
		return typed
	case float64:
		return int(typed)
	case int64:
		return int(typed)
	default:
		return 0
	}
}

func probePromptFromAnyMessages(value any) string {
	switch typed := value.(type) {
	case []upstreamMsg:
		return probePromptText(typed)
	case []any:
		messages := make([]upstreamMsg, 0, len(typed))
		for _, raw := range typed {
			entry, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			role, _ := entry["role"].(string)
			content, _ := entry["content"].(string)
			messages = append(messages, upstreamMsg{Role: role, Content: content})
		}
		return probePromptText(messages)
	default:
		return ""
	}
}

// clampProbeRequestCost applies the same USD ceiling to raw chat probes that
// upstreamChat applies to ordinary probes, without changing their payload
// shape beyond max_tokens.
func clampProbeRequestCost(cfg UpstreamProbeConfig, body any) (any, bool) {
	switch typed := body.(type) {
	case map[string]any:
		requested := probeMaxTokensFromAny(typed["max_tokens"])
		if requested <= 0 {
			return body, true
		}
		effective, allowed := probePromptBudget(cfg, probePromptFromAnyMessages(typed["messages"]), requested)
		if !allowed {
			return body, false
		}
		typed["max_tokens"] = effective
		return typed, true
	case openAIChatRequest:
		effective, allowed := probePromptBudget(cfg, probePromptText(typed.Messages), typed.MaxTokens)
		if !allowed {
			return body, false
		}
		typed.MaxTokens = effective
		return typed, true
	case anthropicChatRequest:
		effective, allowed := probePromptBudget(cfg, probePromptText(typed.Messages), typed.MaxTokens)
		if !allowed {
			return body, false
		}
		typed.MaxTokens = effective
		return typed, true
	default:
		return body, true
	}
}

// versionTokenRE extracts a coarse vendor/version key from a model name so
// "wan2.7-image-pro" and "wan2.7-image" collapse to one probe. It keeps the
// leading vendor token and the first dotted/numeric version marker.
var versionTokenRE = regexp.MustCompile(`([a-z]+[0-9]+(?:[._-][0-9]+)*)`)

// probeDedupeKey returns the group key used to avoid paying twice for the same
// vendor/version of an image or video model. Text models are never collapsed.
// The key keeps modality + vendor/version prefix, discarding capability
// suffixes such as "-pro", "-flash", "-2026-03-03".
func probeDedupeKey(model string) string {
	modality := classifyProbeModality(model)
	if modality == probeModalityText {
		return ""
	}
	lower := strings.ToLower(strings.TrimSpace(model))
	match := versionTokenRE.FindString(lower)
	prefix := match
	if prefix == "" {
		// No numeric version: use the first two hyphen-separated words, which
		// separates "gpt-image" from "flux-image" without paying for each size.
		parts := strings.FieldsFunc(lower, func(r rune) bool {
			return r == '-' || r == '_' || r == '.' || r == ' '
		})
		if len(parts) >= 2 {
			prefix = parts[0] + "-" + parts[1]
		} else if len(parts) == 1 {
			prefix = parts[0]
		}
	}
	return string(rune('0'+int(modality))) + ":" + prefix
}

// selectProbeModels applies the cost policy to a task's model list:
//   - text models are kept (their per-call budget is capped in the probe code);
//   - image/video models are de-duplicated by vendor/version, keeping the
//     lexically first name so the selection is deterministic.
//
// The original model order is otherwise preserved so report identity and
// existing behaviour stay stable.
func selectProbeModels(models []string) []string {
	seen := make(map[string]struct{})
	result := make([]string, 0, len(models))
	for _, model := range models {
		model = strings.TrimSpace(model)
		if model == "" {
			continue
		}
		key := probeDedupeKey(model)
		if key != "" {
			if _, exists := seen[key]; exists {
				continue
			}
			seen[key] = struct{}{}
		}
		result = append(result, model)
	}
	return result
}

// sortedProbeModels returns a stable copy for deterministic test assertions.
func sortedProbeModels(models []string) []string {
	out := append([]string(nil), models...)
	sort.Strings(out)
	return out
}
