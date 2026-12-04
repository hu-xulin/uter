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
	"errors"
	"fmt"

	"github.com/uter-ai/uter/model"
)

// ErrPricingReleaseGateRejected 表示发布被 P0 门禁明确拒绝。
// 该错误必须被管理端翻译为可操作的阻断原因，不得当作普通系统错误。
var ErrPricingReleaseGateRejected = errors.New("pricing release rejected by P0 gate")

// PublishPricingVersionWithGate 是带完整 P0 门禁的发布入口（第 18 章 §18.6）。
//
// 与无门禁的 ActivatePricingVersion 不同，本入口：
//  1. 在事务外先执行统一状态机 + 资格检查 + 审批绑定门禁；
//  2. 门禁拒绝时绝不进入原子激活，当前生效版本与缓存保持不变；
//  3. 门禁通过后才调用现有原子激活（价格行 + 账本 + ACTIVE CAS 同事务）；
//  4. 门禁裁决与激活结果一起返回，供管理端展示真实生效状态。
//
// activate 是可注入的激活实现；生产调用必须传 nil 使用 ActivatePricingVersion，
// 测试注入桩以证明门禁拒绝时激活绝不被调用。
func PublishPricingVersionWithGate(
	ctx context.Context,
	candidate *PricingVersionCandidate,
	gateInput PricingReleaseGateInput,
	activate func(*PricingVersionCandidate) error,
) (PricingReleaseGateDecision, error) {
	if candidate == nil {
		return PricingReleaseGateDecision{
			Allowed: false, ReleaseStatus: model.PricingBlocked, Reason: "nil candidate",
		}, ErrPricingReleaseGateRejected
	}
	// 门禁证据必须绑定真实候选版本身份，禁止调用方传入与候选不一致的渠道/版本。
	gateInput.Evidence.ChannelID = candidate.ChannelID
	gateInput.Evidence.PriceVersionID = candidate.Version
	gateInput.ApprovalTarget.PriceVersionID = candidate.Version
	gateInput.ApprovalTarget.ChannelID = candidate.ChannelID

	decision := EvaluatePricingReleaseGate(ctx, gateInput)
	if !decision.Allowed {
		return decision, fmt.Errorf("%w: %s", ErrPricingReleaseGateRejected, decision.Reason)
	}
	if activate == nil {
		activate = ActivatePricingVersion
	}
	if err := activate(candidate); err != nil {
		// 激活失败：版本未被切换，门禁裁决保留但标记失败原因。
		decision.Allowed = false
		decision.ReleaseStatus = model.PricingValidationFailed
		decision.Reason = "activation failed: " + err.Error()
		return decision, err
	}
	decision.ReleaseStatus = gateInput.ToStatus
	return decision, nil
}
