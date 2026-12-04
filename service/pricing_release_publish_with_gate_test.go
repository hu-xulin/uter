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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/model"
)

func gateCandidate(t *testing.T, channelID int) *PricingVersionCandidate {
	t.Helper()
	records := automaticVersionRecords(t, channelID, "gate-model", "auto")
	return &PricingVersionCandidate{
		ChannelID:  channelID,
		Version:    "gate-version-1",
		TaskID:     "gate-task",
		Records:    records,
		Checks:     buildAutomaticVersionChecks(records, map[string]bool{"gate-model": true, "generic": true}),
		PreparedAt: 1,
	}
}

func gateInputForCandidate(candidate *PricingVersionCandidate) PricingReleaseGateInput {
	approval, target := gateApproval()
	evidence := passingEvidence()
	evidence.ChannelID = candidate.ChannelID
	evidence.PriceVersionID = candidate.Version
	approval.ChannelID = candidate.ChannelID
	approval.PriceVersionID = candidate.Version
	target.ChannelID = candidate.ChannelID
	target.PriceVersionID = candidate.Version
	return PricingReleaseGateInput{
		Mode:                  ReleaseManual,
		FromStatus:            model.PricingApproved,
		ToStatus:              model.PricingPublishing,
		Evidence:              evidence,
		Approval:              &approval,
		ApprovalTarget:        target,
		ApproverID:            "user-200",
		RequireDifferentActor: true,
	}
}

func TestPublishWithGateRejectDoesNotActivate(t *testing.T) {
	setupBatchPricingDB(t)
	resetAutomaticVersionOptions(t)
	candidate := gateCandidate(t, 88)
	input := gateInputForCandidate(candidate)
	// 监测 P0：门禁必须拒绝。
	input.Evidence.MonitoringRisk = MonitoringRiskP0

	called := false
	decision, err := PublishPricingVersionWithGate(context.Background(), candidate, input,
		func(*PricingVersionCandidate) error { called = true; return nil })
	require.Error(t, err)
	require.True(t, errors.Is(err, ErrPricingReleaseGateRejected))
	require.False(t, decision.Allowed)
	require.False(t, called, "gate rejection must never call activate")

	// 真实数据库：没有任何 ACTIVE 版本被写入。
	active, err := model.CurrentActivePricingRelease(88)
	require.NoError(t, err)
	require.Nil(t, active, "rejected publish must leave no active release")
}

func TestPublishWithGateApprovalHashChangeDoesNotActivate(t *testing.T) {
	setupBatchPricingDB(t)
	resetAutomaticVersionOptions(t)
	candidate := gateCandidate(t, 89)
	input := gateInputForCandidate(candidate)
	// 审批后被改草稿：内容哈希变化，原审批失效。
	input.Approval.PriceContentHash = "sha256-tampered-after-approval"

	called := false
	decision, err := PublishPricingVersionWithGate(context.Background(), candidate, input,
		func(*PricingVersionCandidate) error { called = true; return nil })
	require.Error(t, err)
	require.True(t, errors.Is(err, ErrPricingReleaseGateRejected))
	require.False(t, decision.Allowed)
	require.False(t, called, "stale approval must never call activate")
}

func TestPublishWithGateApprovedActivatesRealRelease(t *testing.T) {
	setupBatchPricingDB(t)
	resetAutomaticVersionOptions(t)
	candidate := gateCandidate(t, 90)
	input := gateInputForCandidate(candidate)

	// 使用真实激活实现（nil 注入）。
	decision, err := PublishPricingVersionWithGate(context.Background(), candidate, input, nil)
	require.NoError(t, err)
	require.True(t, decision.Allowed)
	require.Equal(t, model.PricingPublishing, decision.ReleaseStatus)

	// 真实数据库：ACTIVE release 账本存在，发布账本与价格行同事务落库。
	active, err := model.CurrentActivePricingRelease(90)
	require.NoError(t, err)
	require.NotNil(t, active, "approved publish must create an ACTIVE release")
	assert.Equal(t, "gate-task", active.TaskID)
	assert.Equal(t, model.PricingReleaseStatusActive, active.Status)

	rows, err := model.ListChannelModelPricing(90)
	require.NoError(t, err)
	require.NotEmpty(t, rows, "price rows must be committed with the release")
}

func TestPublishWithGateActivationFailureLeavesOldVersion(t *testing.T) {
	setupBatchPricingDB(t)
	resetAutomaticVersionOptions(t)
	candidate := gateCandidate(t, 91)
	input := gateInputForCandidate(candidate)

	// 门禁通过，但激活失败：不得伪装成成功。
	decision, err := PublishPricingVersionWithGate(context.Background(), candidate, input,
		func(*PricingVersionCandidate) error { return errors.New("db write failed") })
	require.Error(t, err)
	require.False(t, decision.Allowed)
	require.Equal(t, model.PricingValidationFailed, decision.ReleaseStatus)
	require.Contains(t, decision.Reason, "db write failed")

	active, err := model.CurrentActivePricingRelease(91)
	require.NoError(t, err)
	require.Nil(t, active)
}
