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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func validRollbackAudit() PricingRollbackAudit {
	return PricingRollbackAudit{
		RollbackID:        "rb-1",
		ChannelID:         7,
		PreviousVersionID: "rel-v2",
		TargetVersionID:   "rel-v1",
		OperatorID:        "100000001",
		Reason:            "上游官方价撤销",
		ApprovalID:        "appr-1",
		Result:            PricingRollbackResultSuccess,
		TargetContentHash: "pdh-v1",
		TargetFXVersion:   "fx-v1",
		CreatedAt:         100,
	}
}

// 施工单 16.12.4 回滚异常矩阵：缺目标、缺哈希、缺权限、缺原因、
// 自回滚、结果非法、审批缺失，全部必须 fail-closed。
func TestValidatePricingRollbackAuditMatrix(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*PricingRollbackAudit)
		wantErr error
	}{
		{"valid", func(*PricingRollbackAudit) {}, nil},
		{"missing target", func(a *PricingRollbackAudit) { a.TargetVersionID = " " }, ErrRollbackTargetMissing},
		{"missing hash", func(a *PricingRollbackAudit) { a.TargetContentHash = "" }, ErrRollbackTargetHashMissing},
		{"missing operator", func(a *PricingRollbackAudit) { a.OperatorID = "" }, ErrRollbackOperatorMissing},
		{"missing reason", func(a *PricingRollbackAudit) { a.Reason = "  " }, ErrRollbackReasonMissing},
		{"self rollback", func(a *PricingRollbackAudit) { a.PreviousVersionID = a.TargetVersionID }, ErrRollbackSelfTarget},
		{"unknown result", func(a *PricingRollbackAudit) { a.Result = "SUCCESS_BUT_NOW" }, ErrRollbackResultUnrecognized},
		{"failed result is auditable", func(a *PricingRollbackAudit) { a.Result = PricingRollbackResultFailed }, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			audit := validRollbackAudit()
			tt.mutate(&audit)
			err := ValidatePricingRollbackAudit(audit)
			if tt.wantErr == nil {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.True(t, errors.Is(err, tt.wantErr), "want %v, got %v", tt.wantErr, err)
		})
	}
}

func TestRequireRollbackApproval(t *testing.T) {
	require.NoError(t, RequireRollbackApproval(true, "appr-1"))
	require.ErrorIs(t, RequireRollbackApproval(true, " "), ErrRollbackApprovalMissing)
	// 普通渠道没有审批号时仍允许回滚，但审计 params 保留 approval_id 空值。
	require.NoError(t, RequireRollbackApproval(false, ""))
}

func TestPricingRollbackAuditParamsCarriesFullTrace(t *testing.T) {
	audit := validRollbackAudit()
	params := PricingRollbackAuditParams(audit)
	for _, key := range []string{
		"rollback_id", "channel_id", "previous_version_id", "target_version_id",
		"operator_id", "reason", "approval_id", "result",
		"target_content_hash", "target_fx_version", "created_at",
	} {
		assert.Contains(t, params, key, "回滚审计必须记录 %s", key)
	}
	assert.Equal(t, "rel-v1", params["target_version_id"])
	assert.Equal(t, "rel-v2", params["previous_version_id"])
	assert.Equal(t, PricingRollbackResultSuccess, params["result"])
}
