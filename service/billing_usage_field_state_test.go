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
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/uter-ai/uter/relaykit/dto"
)

// TestInspectUsageFieldsMatrix 覆盖第 17 章 17.4.3 的异常清单：
// 0 值、缺失、null、类型错误、字符串数字、负数、超范围、未知字段、
// 缓存读写并存、音频分维度、未知计费字段。
func TestInspectUsageFieldsMatrix(t *testing.T) {
	type fieldWant struct {
		name  string
		state UsageFieldState
		value int64
	}
	tests := []struct {
		name     string
		raw      string
		semantic string
		billable bool
		fields   []fieldWant
		unknown  []string
	}{
		{
			name:     "explicit zero is present not missing",
			raw:      `{"prompt_tokens":0,"completion_tokens":0}`,
			semantic: dto.BillingUsageSemanticOpenAI, billable: true,
			fields: []fieldWant{{"input_tokens", UsageFieldPresent, 0}, {"output_tokens", UsageFieldPresent, 0}},
		},
		{
			name:     "missing required field blocks",
			raw:      `{"prompt_tokens":10}`,
			semantic: dto.BillingUsageSemanticOpenAI, billable: false,
			fields: []fieldWant{{"input_tokens", UsageFieldPresent, 10}, {"output_tokens", UsageFieldMissing, 0}},
		},
		{
			name:     "null is invalid",
			raw:      `{"prompt_tokens":null,"completion_tokens":1}`,
			semantic: dto.BillingUsageSemanticOpenAI, billable: false,
			fields: []fieldWant{{"input_tokens", UsageFieldInvalid, 0}},
		},
		{
			name:     "string number is invalid not coerced",
			raw:      `{"prompt_tokens":"12","completion_tokens":1}`,
			semantic: dto.BillingUsageSemanticOpenAI, billable: false,
			fields: []fieldWant{{"input_tokens", UsageFieldInvalid, 0}},
		},
		{
			name:     "negative is invalid",
			raw:      `{"prompt_tokens":-5,"completion_tokens":1}`,
			semantic: dto.BillingUsageSemanticOpenAI, billable: false,
			fields: []fieldWant{{"input_tokens", UsageFieldInvalid, 0}},
		},
		{
			name:     "out of int64 range is invalid",
			raw:      `{"prompt_tokens":99999999999999999999999,"completion_tokens":1}`,
			semantic: dto.BillingUsageSemanticOpenAI, billable: false,
			fields: []fieldWant{{"input_tokens", UsageFieldInvalid, 0}},
		},
		{
			name:     "empty usage all missing",
			raw:      ``,
			semantic: dto.BillingUsageSemanticOpenAI, billable: false,
			fields: []fieldWant{{"input_tokens", UsageFieldMissing, 0}, {"output_tokens", UsageFieldMissing, 0}},
		},
		{
			name:     "null usage all missing",
			raw:      `null`,
			semantic: dto.BillingUsageSemanticOpenAI, billable: false,
			fields: []fieldWant{{"input_tokens", UsageFieldMissing, 0}, {"output_tokens", UsageFieldMissing, 0}},
		},
		{
			name:     "cache read and write coexist",
			raw:      `{"input_tokens":100,"output_tokens":20,"cache_read_input_tokens":30,"cache_creation_input_tokens":10}`,
			semantic: dto.BillingUsageSemanticAnthropic, billable: true,
			fields: []fieldWant{
				{"cache_read_tokens", UsageFieldPresent, 30},
				{"cache_write_tokens", UsageFieldPresent, 10},
			},
		},
		{
			name:     "audio input and output separately",
			raw:      `{"prompt_tokens":100,"completion_tokens":20,"prompt_tokens_details":{"audio_tokens":7},"completion_tokens_details":{"audio_tokens":9}}`,
			semantic: dto.BillingUsageSemanticOpenAI, billable: true,
			fields: []fieldWant{
				{"audio_input_tokens", UsageFieldPresent, 7},
				{"audio_output_tokens", UsageFieldPresent, 9},
			},
		},
		{
			name:     "unknown field recorded not silent",
			raw:      `{"prompt_tokens":1,"completion_tokens":1,"mystery_metric":42}`,
			semantic: dto.BillingUsageSemanticOpenAI, billable: true,
			unknown: []string{"mystery_metric"},
		},
		{
			name:     "anthropic output token missing blocks",
			raw:      `{"input_tokens":100}`,
			semantic: dto.BillingUsageSemanticAnthropic, billable: false,
			fields: []fieldWant{{"output_tokens", UsageFieldMissing, 0}},
		},
		{
			name:     "audio dimension not applicable to anthropic",
			raw:      `{"input_tokens":100,"output_tokens":20}`,
			semantic: dto.BillingUsageSemanticAnthropic, billable: true,
			fields: []fieldWant{{"audio_input_tokens", UsageFieldNotApplicable, 0}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inspection := InspectUsageFields(json.RawMessage(tt.raw), tt.semantic)
			assert.Equal(t, tt.billable, inspection.Billable(), "billable")
			for _, fw := range tt.fields {
				obs := inspection.HasField(fw.name)
				assert.Equal(t, fw.state, obs.State, "field %s state", fw.name)
				if fw.state == UsageFieldPresent {
					assert.Equal(t, fw.value, obs.Value, "field %s value", fw.name)
				} else {
					assert.Zero(t, obs.Value, "non-present field %s must report zero value", fw.name)
				}
			}
			if tt.unknown != nil {
				assert.Equal(t, tt.unknown, inspection.UnknownFields)
			}
			assert.NotEmpty(t, inspection.RawHash)
		})
	}
}

// TestInspectUsageFieldsSameHashSameRaw 锁定证据摘要的稳定性。
func TestInspectUsageFieldsSameHashSameRaw(t *testing.T) {
	raw := json.RawMessage(`{"prompt_tokens":10,"completion_tokens":5}`)
	a := InspectUsageFields(raw, dto.BillingUsageSemanticOpenAI)
	b := InspectUsageFields(raw, dto.BillingUsageSemanticOpenAI)
	assert.Equal(t, a.RawHash, b.RawHash)

	c := InspectUsageFields(json.RawMessage(`{"prompt_tokens":11,"completion_tokens":5}`), dto.BillingUsageSemanticOpenAI)
	assert.NotEqual(t, a.RawHash, c.RawHash)
}

// TestMissingNeverCoercedToZero 直接锁定禁止静默补零的根因约束。
func TestMissingNeverCoercedToZero(t *testing.T) {
	inspection := InspectUsageFields(json.RawMessage(`{"prompt_tokens":10}`), dto.BillingUsageSemanticOpenAI)
	obs := inspection.HasField("output_tokens")
	assert.Equal(t, UsageFieldMissing, obs.State)
	assert.Contains(t, inspection.RequiredMissing, "output_tokens")
	assert.False(t, inspection.Billable())
}
