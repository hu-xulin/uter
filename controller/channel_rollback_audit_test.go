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
package controller

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/service"
)

// TestRollbackReleaseWithoutReproducibleHashIsRejected 锁定第 16 章 16.7 审计前置：
// 没有可复现内容哈希的 release 不得回滚，也不得写出"回滚成功"的审计事件。
// 这防止用一个无法证明内容的版本覆盖当前价格却留下看似合规的审计。
func TestRollbackReleaseWithoutReproducibleHashIsRejected(t *testing.T) {
	db := setupModelListControllerTestDB(t)
	require.NoError(t, db.AutoMigrate(&model.PricingRelease{}, &model.ChannelModelPricing{}, &model.AuditLog{}))

	channel := &model.Channel{Name: "rollback-audit", Status: 1, Type: constant.ChannelTypeOpenAI}
	require.NoError(t, db.Create(channel).Error)

	// 目标 release 存在但没有 PricingDataHash → 不可复现。
	target := &model.PricingRelease{
		ReleaseID:     "target-no-hash",
		ChannelID:     channel.Id,
		Version:       1,
		Status:        model.PricingReleaseStatusActive,
		ModelSnapshot: `{"records":[{"model_name":"m-a"}]}`,
	}
	require.NoError(t, db.Create(target).Error)

	// 前置证明：release 确实存在且仅缺少哈希，排除"查不到 release 被误当缺哈希"。
	found, findErr := model.GetPricingRelease(channel.Id, "target-no-hash")
	require.NoError(t, findErr)
	require.NotNil(t, found, "test fixture must be queryable by the handler")
	require.Empty(t, found.PricingDataHash)

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost,
		fmt.Sprintf("/api/channel/%d/model_pricing/releases/%s/rollback", channel.Id, "target-no-hash"),
		strings.NewReader(`{"reason":"test"}`))
	ctx.Request.Header.Set("Content-Type", "application/json")
	ctx.Params = gin.Params{
		{Key: "id", Value: fmt.Sprintf("%d", channel.Id)},
		{Key: "release_id", Value: "target-no-hash"},
	}
	ctx.Set("id", 42)
	ctx.Set("role", 1)

	RollbackChannelPricingRelease(ctx)

	// 项目统一 API 约定：业务错误用 HTTP 200 + success:false 表达（见 common.ApiErrorMsg），
	// 因此必须以响应体 success 字段判定拒绝，不能用状态码非 200 判定。
	assert.Equal(t, http.StatusOK, recorder.Code)
	var body struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body), "response must be JSON")
	assert.False(t, body.Success, "rollback without reproducible hash must be rejected")
	assert.Contains(t, body.Message, "reproducible content hash")

	// 被拒的回滚不得写入"回滚成功"审计事件。
	var auditCount int64
	require.NoError(t, db.Model(&model.AuditLog{}).
		Where("action = ?", "channel.pricing_release_rollback").Count(&auditCount).Error)
	assert.Zero(t, auditCount, "rejected rollback must not emit success audit")
}

// rollbackAuditRecord 构造可发布的最小价格记录，复用真实 CommitAutomaticPricingVersion
// 发布链，避免绕过 PricingRelease 账本手工造哈希。
func rollbackAuditRecord(t *testing.T, channelID int, modelName string) model.ChannelOfficialPricingRecord {
	t.Helper()
	tier := model.ChannelPricingTier{
		RangeName:          "base",
		Unit:               "per_1m_token",
		InputPerMillionUSD: model.MoneyFromFloatPtr(func() *float64 { v := 1.0; return &v }()),
	}
	view := model.ChannelOfficialPricing{
		Currency: "USD", NormalizedCurrency: "USD", Unit: "per_1m_token",
		Tiers: []model.ChannelPricingTier{tier}, ChannelPrice: &tier,
		ChannelPriceTiers: []model.ChannelPricingTier{tier},
	}
	normalized, err := common.Marshal(view)
	require.NoError(t, err)
	internal, err := common.Marshal(model.ChannelInternalPricing{
		Mode:                "per_1m_token",
		InputUSDPerMillion:  model.MoneyFromFloatPtr(func() *float64 { v := 0.8; return &v }()),
		OutputUSDPerMillion: model.MoneyFromFloatPtr(func() *float64 { v := 0.8; return &v }()),
		Source:              "rollback-audit-test",
	})
	require.NoError(t, err)
	return model.ChannelOfficialPricingRecord{
		ChannelId: channelID, Provider: "generic", ModelProvider: "generic",
		ModelName: modelName, Currency: "USD",
		NormalizedPricing: string(normalized), InternalPricing: string(internal),
		Source: "rollback-audit-test", FetchedAt: 1,
	}
}

// TestRollbackReleaseWritesAuditWithFullTrace 锁定 16.7.4 成功路径：
// 回滚成功后必须写出带完整追溯字段（目标版本/内容哈希/汇率版本/操作者/审批来源）
// 的操作审计事件，且只有一条，不能把"回滚成功"当作无记录的隐式操作。
func TestRollbackReleaseWritesAuditWithFullTrace(t *testing.T) {
	db := setupModelListControllerTestDB(t)
	require.NoError(t, db.AutoMigrate(
		&model.PricingRelease{}, &model.ChannelModelPricing{}, &model.AuditLog{}, &model.Option{},
	))
	previousOptions := common.OptionMap
	common.OptionMap = map[string]string{}
	t.Cleanup(func() { common.OptionMap = previousOptions })

	channel := &model.Channel{Name: "rollback-success", Status: 1, Type: constant.ChannelTypeOpenAI}
	require.NoError(t, db.Create(channel).Error)
	channelID := channel.Id
	records := []model.ChannelOfficialPricingRecord{rollbackAuditRecord(t, channelID, "m-a")}

	// v1：可回滚目标；v2：当前活动版本。两次发布都走真实账本，PricingDataHash 自动生成。
	_, err := service.CommitAutomaticPricingVersion(channelID, "audit-v1", "v1", "", records, []string{"m-a"})
	require.NoError(t, err)
	views, err := service.ListAutomaticPricingReleases(channelID, 0)
	require.NoError(t, err)
	require.NotEmpty(t, views)
	targetID := views[len(views)-1].ReleaseID // 最早一条 = v1 目标
	target, err := model.GetPricingRelease(channelID, targetID)
	require.NoError(t, err)
	require.NotNil(t, target)
	require.NotEmpty(t, target.PricingDataHash, "real release must carry reproducible hash")

	base, err := service.CaptureUterRoutePricingBase(channelID)
	require.NoError(t, err)
	require.NotEmpty(t, base)
	_, err = service.CommitAutomaticPricingVersion(channelID, "audit-v2", "v2", base, records, []string{"m-a"})
	require.NoError(t, err)

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost,
		fmt.Sprintf("/api/channel/%d/model_pricing/releases/%s/rollback", channelID, targetID),
		strings.NewReader(`{"reason":"rollback audit e2e"}`))
	ctx.Request.Header.Set("Content-Type", "application/json")
	ctx.Params = gin.Params{
		{Key: "id", Value: fmt.Sprintf("%d", channelID)},
		{Key: "release_id", Value: targetID},
	}
	ctx.Set("id", 42)
	ctx.Set("role", 1)

	RollbackChannelPricingRelease(ctx)

	var body struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body), "response must be JSON: %s", recorder.Body.String())
	require.True(t, body.Success, "successful rollback must report success, got: %s", recorder.Body.String())

	var audits []model.AuditLog
	require.NoError(t, db.Where("action = ?", "channel.pricing_release_rollback").Find(&audits).Error)
	require.Len(t, audits, 1, "successful rollback must emit exactly one audit event")
	assert.Equal(t, 42, audits[0].UserId)
	assert.Contains(t, audits[0].Content, targetID)

	require.NotNil(t, audits[0].Other.Op, "audit must carry the operation detail")
	// AuditFields 以 json.RawMessage 保存原始值，重新编解码到强类型结构再断言。
	encodedParams, err := common.Marshal(audits[0].Other.Op.Params)
	require.NoError(t, err)
	var params struct {
		TargetVersionID   string `json:"target_version_id"`
		TargetContentHash string `json:"target_content_hash"`
		Result            string `json:"result"`
		OperatorID        string `json:"operator_id"`
		Reason            string `json:"reason"`
		PreviousVersionID string `json:"previous_version_id"`
		Authorization     string `json:"authorization"`
	}
	require.NoError(t, common.Unmarshal(encodedParams, &params))
	assert.Equal(t, targetID, params.TargetVersionID)
	assert.Equal(t, target.PricingDataHash, params.TargetContentHash)
	assert.Equal(t, "SUCCESS", params.Result)
	assert.Equal(t, "42", params.OperatorID)
	assert.Equal(t, "rollback audit e2e", params.Reason)
	assert.NotEmpty(t, params.PreviousVersionID)
	assert.Equal(t, "ChannelSensitiveWrite", params.Authorization)
}
