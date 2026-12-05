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
	"errors"
	"fmt"
	"strings"

	"github.com/uter-ai/uter/common"
)

// ResponseModelFact is the immutable observation Uter recorded for one real
// gateway request: the model the client asked for, the model we sent upstream,
// and the model the upstream said it actually served. It is derived from the
// consume log's public `response_model` field, never invented, so a substituted
// model is only reported when a real charge proved the mismatch.
type ResponseModelFact struct {
	RequestedModel string `json:"requested_model"`
	UpstreamModel  string `json:"upstream_model"`
	ReturnedModel  string `json:"returned_model"`
}

// ModelSubstitution is one observed upstream substitution for a channel: the
// model Uter sold (request alias) and the different model the upstream actually
// returned. SourceRequestID lets reconciliation and the UI trace the fact back
// to the exact charge that proved it.
type ModelSubstitution struct {
	ChannelID       int    `json:"channel_id"`
	RequestedModel  string `json:"requested_model"`
	ReturnedModel   string `json:"returned_model"`
	SourceRequestID string `json:"source_request_id,omitempty"`
}

// responseModelMatches mirrors relay/common ResponseModel.matches: an upstream
// declaration is compatible when it equals, extends or is extended by the
// requested/upstream model (dated variants and provider paths included). It is
// kept here so the model layer can classify a stored fact without importing
// relay, which would be a dependency cycle.
func responseModelMatches(returned string, expected ...string) bool {
	returned = strings.ToLower(strings.TrimSpace(returned))
	if returned == "" {
		return false
	}
	for _, raw := range expected {
		name := strings.ToLower(strings.TrimSpace(raw))
		if name != "" && (strings.HasPrefix(returned, name) || strings.HasSuffix(returned, name)) {
			return true
		}
	}
	return false
}

// ResponseModelSubstituted reports whether a stored observation proves the
// upstream served a genuinely different model than requested. Absent or
// compatible observations are never substitutions (fail-closed toward "no
// evidence of substitution").
func ResponseModelSubstituted(fact ResponseModelFact) bool {
	fact.ReturnedModel = strings.TrimSpace(fact.ReturnedModel)
	if fact.ReturnedModel == "" {
		return false
	}
	return !responseModelMatches(fact.ReturnedModel, fact.RequestedModel, fact.UpstreamModel)
}

// responseModelFromLogOther extracts a stored response_model observation from a
// consume log's `other` JSON. It returns false when the field is absent or
// malformed, so a broken log never manufactures a substitution claim.
func responseModelFromLogOther(other string) (ResponseModelFact, bool) {
	if strings.TrimSpace(other) == "" {
		return ResponseModelFact{}, false
	}
	var envelope struct {
		ResponseModel *ResponseModelFact `json:"response_model"`
	}
	if err := common.UnmarshalJsonStr(other, &envelope); err != nil || envelope.ResponseModel == nil {
		return ResponseModelFact{}, false
	}
	return *envelope.ResponseModel, true
}

// GetResponseModelFactByRequest returns the model observation recorded for one
// real gateway request. It is the authoritative, immutable proof used by
// reconciliation to decide whether an upstream substitution happened.
func GetResponseModelFactByRequest(requestID string) (ResponseModelFact, bool) {
	if LOG_DB == nil || strings.TrimSpace(requestID) == "" {
		return ResponseModelFact{}, false
	}
	var log Log
	err := LOG_DB.Where("request_id = ? AND type = ?", requestID, LogTypeConsume).
		Order("id desc").First(&log).Error
	if err != nil {
		return ResponseModelFact{}, false
	}
	return responseModelFromLogOther(log.Other)
}

// ListChannelModelSubstitutions aggregates the distinct upstream substitutions
// observed on real charges for a channel. Only mismatching observations count;
// a single substitution is enough to flag the sold model as unreliable. The
// limit bounds the scan so a busy log table cannot stall a form render.
func ListChannelModelSubstitutions(channelID int, limit int) []ModelSubstitution {
	result, _ := ListChannelModelSubstitutionsChecked(channelID, limit)
	return result
}

// ListChannelModelSubstitutionsChecked preserves storage errors for safety-critical
// callers. The legacy wrapper above remains best-effort for display-only callers;
// auto-add decisions must not interpret an unavailable log store as "no substitutions".
func ListChannelModelSubstitutionsChecked(channelID int, limit int) ([]ModelSubstitution, error) {
	if channelID <= 0 {
		return nil, errors.New("channel ID is required to list model substitutions")
	}
	if LOG_DB == nil {
		return nil, errors.New("log database is not initialized")
	}
	if limit <= 0 || limit > 2000 {
		limit = 500
	}
	var logs []Log
	err := LOG_DB.Where("channel_id = ? AND type = ?", channelID, LogTypeConsume).
		Order("id desc").Limit(limit).Find(&logs).Error
	if err != nil {
		return nil, fmt.Errorf("list channel model substitutions: %w", err)
	}
	seen := make(map[string]struct{})
	result := make([]ModelSubstitution, 0)
	for _, entry := range logs {
		fact, ok := responseModelFromLogOther(entry.Other)
		if !ok || !ResponseModelSubstituted(fact) {
			continue
		}
		requested := strings.TrimSpace(fact.RequestedModel)
		key := requested + "\x00" + fact.ReturnedModel
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, ModelSubstitution{
			ChannelID:       channelID,
			RequestedModel:  requested,
			ReturnedModel:   fact.ReturnedModel,
			SourceRequestID: entry.RequestId,
		})
	}
	return result, nil
}
