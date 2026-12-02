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
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

const (
	// A channel wizard can display a few hundred catalog models. A deliberate
	// probe button is allowed to spend a tiny amount, but never on an unbounded
	// list; the UI must narrow the selection before hitting this cap.
	modelSubstitutionProbeMaxModels = 200
	modelSubstitutionProbeWorkers   = 4
	modelSubstitutionProbeTimeout   = 15 * time.Second
)

// ModelSubstitutionProbeResult is one explicit upstream identity check. The
// probe sends the model the operator is about to sell (through the channel's
// mapping, when present) and records the model id the upstream declares in its
// response. It is evidence, not an automatic price source.
type ModelSubstitutionProbeResult struct {
	RequestedModel string `json:"requested_model"`
	UpstreamModel  string `json:"upstream_model,omitempty"`
	ReturnedModel  string `json:"returned_model,omitempty"`
	Status         int    `json:"status,omitempty"`
	Substituted    bool   `json:"substituted"`
	Error          string `json:"error,omitempty"`
}

// ParseModelMapping decodes a channel's alias -> upstream-model JSON for the
// substitution probe. Malformed JSON fails closed to an empty mapping, exactly
// like the monitor path, so an invalid draft never sends an arbitrary name.
func ParseModelMapping(raw string) map[string]string {
	return parseChannelModelMapping(raw)
}

// MaxModelSubstitutionProbeModels exposes the UI/API cap as one source of
// truth so the browser can disable the button with the same limit the server
// enforces.
func MaxModelSubstitutionProbeModels() int {
	return modelSubstitutionProbeMaxModels
}

// ProbeModelSubstitutions performs a small, explicit chat completion for each
// requested model and compares the upstream-declared response model with both
// the sold alias and the mapped upstream name. Dated aliases and provider
// paths are compatible, matching the gateway's response_model contract.
//
// This helper is called only from an operator-initiated endpoint and must
// never be wired into automatic scheduled work: every call may spend tokens.
func ProbeModelSubstitutions(
	ctx context.Context,
	baseURL string,
	apiKey string,
	protocol string,
	mapping map[string]string,
	models []string,
) []ModelSubstitutionProbeResult {
	names := selectProbeModels(models)
	results := make([]ModelSubstitutionProbeResult, len(names))
	if len(names) == 0 || strings.TrimSpace(baseURL) == "" || strings.TrimSpace(apiKey) == "" {
		for i, name := range names {
			results[i] = ModelSubstitutionProbeResult{
				RequestedModel: name,
				Error:          "base url or api key is empty",
			}
		}
		return results
	}
	if protocol == "" {
		protocol = UpstreamProtocolOpenAI
	}

	sem := make(chan struct{}, modelSubstitutionProbeWorkers)
	var wg sync.WaitGroup
	for i, name := range names {
		wg.Add(1)
		sem <- struct{}{}
		go func(index int, requested string) {
			defer wg.Done()
			defer func() { <-sem }()
			results[index] = probeOneModelSubstitution(ctx, baseURL, apiKey, protocol, mapping, requested)
		}(i, name)
	}
	wg.Wait()
	return results
}

func probeOneModelSubstitution(
	ctx context.Context,
	baseURL string,
	apiKey string,
	protocol string,
	mapping map[string]string,
	requested string,
) ModelSubstitutionProbeResult {
	row := ModelSubstitutionProbeResult{RequestedModel: requested}
	upstreamModel := upstreamModelName(mapping, requested)
	row.UpstreamModel = upstreamModel

	probeCtx, cancel := context.WithTimeout(ctx, modelSubstitutionProbeTimeout)
	defer cancel()
	cfg := UpstreamProbeConfig{
		BaseURL:       baseURL,
		APIKey:        apiKey,
		Model:         requested,
		UpstreamModel: upstreamModel,
		Protocol:      protocol,
		Depth:         UpstreamDepthQuick,
		Timeout:       modelSubstitutionProbeTimeout,
	}

	var body any
	if protocol == UpstreamProtocolAnthropic {
		body = anthropicChatRequest{
			Model:     upstreamModel,
			Messages:  []upstreamMsg{{Role: "user", Content: "1+1="}},
			MaxTokens: 1,
		}
	} else {
		body = map[string]any{
			"model":       upstreamModel,
			"messages":    []upstreamMsg{{Role: "user", Content: "1+1="}},
			"max_tokens":  1,
			"temperature": 0,
		}
	}

	status, responseBody, err := upstreamRawChat(probeCtx, cfg, body)
	row.Status = status
	if err != nil {
		row.Error = compactProbeError(err)
		return row
	}
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		row.Error = fmt.Sprintf("upstream returned HTTP %d", status)
		return row
	}
	returned := parseUpstreamResponseModel(responseBody)
	row.ReturnedModel = returned
	if returned == "" {
		row.Error = "upstream response did not declare a model"
		return row
	}
	row.Substituted = model.ResponseModelSubstituted(model.ResponseModelFact{
		RequestedModel: requested,
		UpstreamModel:  upstreamModel,
		ReturnedModel:  returned,
	})
	return row
}

func parseUpstreamResponseModel(body []byte) string {
	var parsed struct {
		Model string `json:"model"`
	}
	if common.Unmarshal(body, &parsed) != nil {
		return ""
	}
	return strings.TrimSpace(parsed.Model)
}

func compactProbeError(err error) string {
	if err == nil {
		return ""
	}
	message := strings.TrimSpace(err.Error())
	const maxLength = 300
	if len(message) > maxLength {
		return message[:maxLength] + "..."
	}
	return message
}

// observedSubstitutionMap collects substitutions already proven by a channel's
// real charges. Monitor runs consult it before spending anything: a model with
// a proven substitution must be reported as fail-closed, not probed as if the
// sold alias still reached the intended upstream model.
func observedSubstitutionMap(channelID int) map[string]string {
	result := map[string]string{}
	for _, item := range model.ListChannelModelSubstitutions(channelID, 500) {
		requested := strings.TrimSpace(item.RequestedModel)
		returned := strings.TrimSpace(item.ReturnedModel)
		if requested != "" && returned != "" {
			result[requested] = returned
		}
	}
	return result
}

// substitutedMonitorResult is the zero-spend result written for a model whose
// upstream substitution is already known. It intentionally fails the model so
// an old task with a substituted selection cannot quietly pass.
func substitutedMonitorResult(requested, returned string) *UpstreamMonitorResult {
	return &UpstreamMonitorResult{
		Score:   0,
		Verdict: UpstreamVerdictFail,
		Error: fmt.Sprintf(
			"MODEL_SUBSTITUTED: upstream returned %q for requested %q; monitor skipped to avoid probing a different model",
			returned, requested,
		),
		FinishedAt: time.Now(),
	}
}
