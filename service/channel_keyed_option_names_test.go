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

	"github.com/stretchr/testify/assert"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/setting/channel_weight"
	"github.com/uter-ai/uter/setting/custom_pricing"
)

// setting/custom_pricing 与 setting/channel_weight 因被 model 包引用（channel_cache.go）
// 而不能反向 import model，其键名只能保持字面量。本测试钉住这些字面量与
// model 级联清理清单一致，任何一侧改名都会在这里失败，防止渠道删除漏清孤儿键。
func TestChannelKeyedOptionNamesMatchCascadeRegistry(t *testing.T) {
	assert.Equal(t, model.ChannelPriceSettingOptionKey, custom_pricing.ChannelPriceOptionKey)
	assert.Equal(t, model.ChannelModelWeightOptionKey, channel_weight.ChannelModelWeightOptionKey)

	// service 层别名必须来自 model 常量（编译期即成立，这里额外钉住键值）。
	assert.Equal(t, model.ChannelPricingScheduleOptionKey, ChannelPricingScheduleKey)
	assert.Equal(t, model.UterRoutePricingVersionOptionPrefix, pricingVersionStatePrefix)
	assert.Equal(t, model.ChannelPricingAutoVerifyOptionPrefix, ChannelPricingAutoVerifyPrefix)
	assert.Equal(t, model.ChannelPricingCatalogVerifyPrefix, ChannelPricingCatalogVerifyPrefix)
	assert.Equal(t, model.ChannelPricingWriteVerifyOptionPrefix, ChannelPricingWriteVerifyPrefix)
	assert.Equal(t, model.ChannelPricingIdentityOptionPrefix, channelPricingIdentityKeyPrefix)
	assert.Equal(t, model.UterAPIKeyHealthOptionKey, UterAPIKeyHealthOption)
	assert.Equal(t, model.UterAPIKeyHealthEventOptionPrefix, UterAPIKeyHealthEventPrefix)
	assert.Equal(t, model.GenericUpstreamSyncBackoffOptionKey, genericUpstreamBackoffKey)
	assert.Equal(t, model.GenericUpstreamSyncStateOptionKey, genericUpstreamSyncStateKey)
	assert.Equal(t, model.GenericUpstreamBillingGroupsKey, GenericUpstreamBillingGroupKey)
	assert.Equal(t, model.UterAPISyncStateOptionKey, uterAPIUpstreamSyncStateKey)
	assert.Equal(t, model.UterAPISyncBackoffOptionKey, uterAPIUpstreamBackoffKey)
	assert.Equal(t, model.UterRouteChannelSyncStateOptionKey, uterRouteChannelSyncStateKey)
	assert.Equal(t, model.BailianChannelSyncStateOptionKey, bailianChannelSyncStateKey)
	assert.Equal(t, model.BailianCatalogSnapshotOptionKey, BailianCatalogSnapshotKey)
	assert.Equal(t, model.BailianSyncStatusOptionKey, BailianSyncStatusKey)
}
