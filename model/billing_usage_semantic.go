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
package model

import (
	"strings"

	"github.com/uter-ai/uter/common"
)

// UsageSemanticAnthropic marks the Claude token convention, where
// prompt_tokens is the non-cached base input and cache read/creation tokens
// are reported separately. Every other convention folds cache into
// prompt_tokens, which is the OpenAI/aggregate convention.
const UsageSemanticAnthropic = "anthropic"

// UsageSemanticFromLogOther reads the usage_semantic marker recorded on a
// consume log. The marker is written by the settlement path next to the frozen
// usage breakdown, so it is the authoritative statement of which token
// convention that breakdown uses. An absent marker returns "" rather than a
// guess, letting the caller tell "not recorded" apart from "recorded default".
func UsageSemanticFromLogOther(other string) string {
	if strings.TrimSpace(other) == "" {
		return ""
	}
	var envelope struct {
		UsageSemantic string `json:"usage_semantic"`
	}
	if err := common.UnmarshalJsonStr(other, &envelope); err != nil {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(envelope.UsageSemantic))
}

// GetUsageSemanticByRequest returns the token convention recorded for one real
// gateway request. Reconciliation uses it to normalise the frozen usage
// breakdown before comparing it with the probe response, which always reports
// the aggregate (cache-inclusive) prompt count.
func GetUsageSemanticByRequest(requestID string) (string, bool) {
	if LOG_DB == nil || strings.TrimSpace(requestID) == "" {
		return "", false
	}
	var log Log
	err := LOG_DB.Where("request_id = ? AND type = ?", requestID, LogTypeConsume).
		Order("id desc").First(&log).Error
	if err != nil {
		return "", false
	}
	semantic := UsageSemanticFromLogOther(log.Other)
	if semantic == "" {
		return "", false
	}
	return semantic, true
}
