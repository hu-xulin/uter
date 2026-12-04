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
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/uter-ai/uter/model"
)

// TestP0VerificationStatusBlocksBillingGate 证明第 17 章 P0 偏差不会被放行：
// 统一核验状态判为 BLOCKED / 差异类状态时，价格侧的既有生产门禁
// (ChannelPricingBillableReason) 对 needs_review 行必须返回拒绝原因。
//
// 这里复用既有门禁而非新建第二套：needs_review 是 P0 偏差在价格行的落点，
// 若该门禁放行，统一状态收敛就失去阻断意义。
func TestP0VerificationStatusBlocksBillingGate(t *testing.T) {
	blockingStatuses := []BillingVerificationStatus{
		VerifyCostMismatch, VerifyBillMismatch, VerifyUsageMismatch, VerifyPriceMismatch,
		VerifyEvidenceMissing, VerifyUpstreamUnverified, VerifyBlocked, VerifyError, VerifyPending,
	}
	for _, status := range blockingStatuses {
		assert.False(t, status.IsPass(), "status %s must not authorize billing", status)
	}
	assert.True(t, VerifyPass.IsPass())

	// 生产门禁对 needs_review / official_only 行必须拒绝计费。
	row := model.ChannelModelPricing{PricingStatus: model.ChannelPricingStatusNeedsReview}
	reason := model.ChannelPricingBillableReason(row, "", time.Now())
	assert.NotEmpty(t, reason, "needs_review price must not be billable")
	row.PricingStatus = model.ChannelPricingStatusOfficialOnly
	assert.NotEmpty(t, model.ChannelPricingBillableReason(row, "", time.Now()), "official_only price must not be billable")
}
