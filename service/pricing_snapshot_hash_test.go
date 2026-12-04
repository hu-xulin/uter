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
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/model"
)

// 施工单 16.4：版本内容哈希必须覆盖完整业务快照、可复现、且对业务语义
// 变化敏感。这些测试直接消费生产函数 buildPricingFingerprints，不建第二套
// 哈希实现。

func hashFixtureInput(t *testing.T) PricingFingerprintInput {
	t.Helper()
	return PricingFingerprintInput{
		ChannelID: 7,
		ModelSet:  []string{"gpt-6-luna", "claude-sonnet-5"},
		Records: []model.ChannelOfficialPricingRecord{
			{
				ChannelId: 7, Provider: "uterroute", ModelProvider: "uterroute",
				ModelName: "gpt-6-luna", Currency: "USD",
				NormalizedPricing: `{"currency":"USD","unit":"per_1m_token"}`,
				InternalPricing:   `{"mode":"per_1m_token","input":1}`,
				PurchasePricing:   `{"pricing":{"mode":"per_1m_token","input":0.5}}`,
			},
			{
				ChannelId: 7, Provider: "uterroute", ModelProvider: "uterroute",
				ModelName: "claude-sonnet-5", Currency: "USD",
				NormalizedPricing: `{"currency":"USD","unit":"per_1m_token"}`,
				InternalPricing:   `{"mode":"per_1m_token","input":3}`,
			},
		},
		SourceVersions: map[string]string{"catalog": "v1", "evidence": "e1"},
		RuleVersions:   map[string]string{"pricing_rule": "r1", "expression": "x1"},
		FXVersion:      "fx-v1",
	}
}

func fingerprintOf(t *testing.T, input PricingFingerprintInput) (string, string) {
	t.Helper()
	modelSetHash, dataHash, err := buildPricingFingerprints(input)
	require.NoError(t, err)
	require.NotEmpty(t, modelSetHash)
	require.NotEmpty(t, dataHash)
	return modelSetHash, dataHash
}

func TestPricingSnapshotHashIsDeterministic(t *testing.T) {
	base := hashFixtureInput(t)

	// 输入顺序不同但业务语义相同：模型集合、记录、map 键顺序全部打乱。
	reordered := hashFixtureInput(t)
	reordered.ModelSet = []string{"claude-sonnet-5", "gpt-6-luna", "gpt-6-luna"}
	reordered.Records = []model.ChannelOfficialPricingRecord{
		base.Records[1], base.Records[0],
	}
	reordered.SourceVersions = map[string]string{"evidence": "e1", "catalog": "v1"}
	reordered.RuleVersions = map[string]string{"expression": "x1", "pricing_rule": "r1"}

	wantModel, wantData := fingerprintOf(t, base)
	gotModel, gotData := fingerprintOf(t, reordered)
	assert.Equal(t, wantModel, gotModel, "相同快照不同输入顺序必须得到相同的模型集合哈希")
	assert.Equal(t, wantData, gotData, "相同快照不同输入顺序必须得到相同的数据哈希")

	// 同一输入重复计算必须一致。
	_, again := fingerprintOf(t, base)
	assert.Equal(t, wantData, again)
}

func TestPricingSnapshotHashChangesWithBusinessSemantics(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*PricingFingerprintInput)
	}{
		{"price", func(in *PricingFingerprintInput) {
			in.Records[0].InternalPricing = `{"mode":"per_1m_token","input":2}`
		}},
		{"dimension", func(in *PricingFingerprintInput) {
			in.Records[0].NormalizedPricing = `{"currency":"USD","unit":"per_token"}`
		}},
		{"condition", func(in *PricingFingerprintInput) {
			in.Records[0].ServiceTier = "priority"
		}},
		{"purchase evidence", func(in *PricingFingerprintInput) {
			in.Records[0].PurchasePricing = `{"pricing":{"mode":"per_1m_token","input":0.9}}`
		}},
		{"exchange rate version", func(in *PricingFingerprintInput) {
			in.FXVersion = "fx-v2"
		}},
		{"billing rule version", func(in *PricingFingerprintInput) {
			in.RuleVersions["pricing_rule"] = "r2"
		}},
		{"official source version", func(in *PricingFingerprintInput) {
			in.SourceVersions["catalog"] = "v2"
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			base := hashFixtureInput(t)
			mutated := hashFixtureInput(t)
			tt.mutate(&mutated)
			_, want := fingerprintOf(t, base)
			_, got := fingerprintOf(t, mutated)
			assert.NotEqual(t, want, got, "业务语义变化 %s 必须改变哈希", tt.name)
		})
	}
}

func TestPricingSnapshotHashRejectsEmptySnapshot(t *testing.T) {
	_, _, err := buildPricingFingerprints(PricingFingerprintInput{ChannelID: 7})
	require.Error(t, err, "空快照必须 fail-closed，不得生成看起来有效的哈希")

	missingModels := hashFixtureInput(t)
	missingModels.ModelSet = nil
	_, _, err = buildPricingFingerprints(missingModels)
	require.Error(t, err)

	missingRecords := hashFixtureInput(t)
	missingRecords.Records = nil
	_, _, err = buildPricingFingerprints(missingRecords)
	require.Error(t, err)
}

func TestCandidateVersionIDOrderIndependent(t *testing.T) {
	input := hashFixtureInput(t)
	forward := candidateVersionID(input.Records)
	input.Records = []model.ChannelOfficialPricingRecord{input.Records[1], input.Records[0]}
	backward := candidateVersionID(input.Records)
	assert.Equal(t, forward, backward, "候选版本 ID 不得依赖记录顺序")
}
