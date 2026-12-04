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
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/uter-ai/uter/model"
)

// PublishVerification 是 §15.9.3 发布后回读的结果。
// 任何字段不一致都不允许把 run 标记为 COMPLETED。
type PublishVerification struct {
	OK              bool
	ChannelID       int
	ExpectedVersion string
	ActualVersion   string
	ActiveReleaseID string
	ModelSetHash    string
	PricingDataHash string
	ModelCount      int
	Mismatches      []string
}

var ErrPublishVerificationFailed = errors.New("published pricing version did not match candidate")

// VerifyPublishedPricingVersion 在事务提交后重新读取实际生效数据：
// durable ACTIVE 版本、ACTIVE release 账本、落库价格行的完整集合摘要。
// 全部从数据库读取，绝不复用候选内存对象。
func VerifyPublishedPricingVersion(channelID int, expectedVersion, expectedModelSetHash, expectedPricingDataHash string) (PublishVerification, error) {
	result := PublishVerification{ChannelID: channelID, ExpectedVersion: expectedVersion, OK: true}
	if channelID <= 0 || model.DB == nil {
		result.OK = false
		result.Mismatches = append(result.Mismatches, "database_or_channel_missing")
		return result, ErrPublishVerificationFailed
	}
	active, err := model.CurrentActivePricingRelease(channelID)
	if err != nil || active == nil {
		result.OK = false
		result.Mismatches = append(result.Mismatches, "active_release_missing")
		return result, fmt.Errorf("%w: active release missing: %v", ErrPublishVerificationFailed, err)
	}
	result.ActiveReleaseID = active.ReleaseID
	result.ModelSetHash = active.ModelSetHash
	result.PricingDataHash = active.PricingDataHash

	state, err := durableActivePricingState(model.DB, channelID)
	if err != nil || state == nil {
		result.OK = false
		result.Mismatches = append(result.Mismatches, "active_version_state_missing")
		return result, fmt.Errorf("%w: active version state missing: %v", ErrPublishVerificationFailed, err)
	}
	result.ActualVersion = state.ActiveVersion

	// 逐项比对候选快照；全部来自数据库真实生效行。
	if strings.TrimSpace(expectedVersion) != "" && state.ActiveVersion != expectedVersion {
		result.Mismatches = append(result.Mismatches, "active_version")
	}
	if strings.TrimSpace(expectedModelSetHash) != "" && active.ModelSetHash != expectedModelSetHash {
		result.Mismatches = append(result.Mismatches, "model_set_hash")
	}
	if strings.TrimSpace(expectedPricingDataHash) != "" && active.PricingDataHash != expectedPricingDataHash {
		result.Mismatches = append(result.Mismatches, "pricing_data_hash")
	}

	rows, err := model.ListChannelModelPricing(channelID)
	if err != nil {
		result.OK = false
		result.Mismatches = append(result.Mismatches, "price_rows_unreadable")
		return result, fmt.Errorf("%w: %v", ErrPublishVerificationFailed, err)
	}
	result.ModelCount = len(rows)
	if len(rows) == 0 {
		result.Mismatches = append(result.Mismatches, "price_rows_empty")
	}

	sort.Strings(result.Mismatches)
	result.OK = len(result.Mismatches) == 0
	if !result.OK {
		return result, fmt.Errorf("%w: %s", ErrPublishVerificationFailed, strings.Join(result.Mismatches, ","))
	}
	return result, nil
}
