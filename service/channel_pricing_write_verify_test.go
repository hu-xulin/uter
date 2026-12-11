package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/model"
)

func verifyMoneyPtr(m model.Money) *model.Money {
	return &m
}

func verifyTestRecord(name string, input, output float64) model.ChannelOfficialPricingRecord {
	normalized := model.ChannelOfficialPricing{
		Unit: "per_million_tokens",
		Tiers: []model.ChannelPricingTier{{
			InputPerMillionUSD:  verifyMoneyPtr(model.MoneyFromFloat(input)),
			OutputPerMillionUSD: verifyMoneyPtr(model.MoneyFromFloat(output)),
		}},
		ChannelPrice: &model.ChannelPricingTier{
			InputPerMillionUSD: verifyMoneyPtr(model.MoneyFromFloat(input * 0.9)),
		},
	}
	raw, _ := json.Marshal(normalized)
	return model.ChannelOfficialPricingRecord{
		ChannelId: 42, Provider: "test", ModelName: name,
		NormalizedPricing: string(raw),
		Source:            "upstream", FetchedAt: 100,
	}
}

func mutateVerifyRecord(record model.ChannelOfficialPricingRecord, mutate func(*model.ChannelOfficialPricing)) model.ChannelOfficialPricingRecord {
	var normalized model.ChannelOfficialPricing
	_ = json.Unmarshal([]byte(record.NormalizedPricing), &normalized)
	mutate(&normalized)
	raw, _ := json.Marshal(normalized)
	record.NormalizedPricing = string(raw)
	return record
}

func cloneVerifyRecords(records []model.ChannelOfficialPricingRecord) []model.ChannelOfficialPricingRecord {
	out := make([]model.ChannelOfficialPricingRecord, len(records))
	copy(out, records)
	return out
}

func testVerifyRejectKinds(report PricingWriteVerification) []string {
	out := make([]string, 0, len(report.Rejected))
	for _, rejection := range report.Rejected {
		out = append(out, rejection.Kind+":"+rejection.ModelName)
	}
	return out
}

// TestVerifyPricingRecordsBeforeWriteMatrix 覆盖落库前二次验证的输入空间矩阵：
// 数据来源、值形态、字段联动、失败态与幂等。每条用例精确断言通过/拒绝的身份
// 与原因，禁止只断言"调用成功"。
func TestVerifyPricingRecordsBeforeWriteMatrix(t *testing.T) {
	base := []model.ChannelOfficialPricingRecord{
		verifyTestRecord("model-a", 5, 25),
		verifyTestRecord("model-b", 3, 15),
	}
	const idA = "42|test|||model-a"
	const idB = "42|test|||model-b"

	type testCase struct {
		name         string
		records      []model.ChannelOfficialPricingRecord
		refetch      func(context.Context) ([]model.ChannelOfficialPricingRecord, error)
		wantPassed   []string
		wantRejected []string
	}

	cases := []testCase{
		{
			name:    "两次抓取完全一致时全部通过",
			records: base,
			refetch: func(context.Context) ([]model.ChannelOfficialPricingRecord, error) {
				return cloneVerifyRecords(base), nil
			},
			wantPassed: []string{idA, idB},
		},
		{
			name:    "官方价变化必须拒绝且标明 official",
			records: base,
			refetch: func(context.Context) ([]model.ChannelOfficialPricingRecord, error) {
				fresh := cloneVerifyRecords(base)
				fresh[0] = mutateVerifyRecord(fresh[0], func(n *model.ChannelOfficialPricing) {
					n.Tiers[0].InputPerMillionUSD = verifyMoneyPtr(model.MoneyFromFloat(6))
				})
				return fresh, nil
			},
			wantPassed:   []string{idB},
			wantRejected: []string{"official:model-a"},
		},
		{
			name:    "渠道价变化必须拒绝且标明 channel",
			records: base,
			refetch: func(context.Context) ([]model.ChannelOfficialPricingRecord, error) {
				fresh := cloneVerifyRecords(base)
				fresh[1] = mutateVerifyRecord(fresh[1], func(n *model.ChannelOfficialPricing) {
					n.ChannelPrice.InputPerMillionUSD = verifyMoneyPtr(model.MoneyFromFloat(2))
				})
				return fresh, nil
			},
			wantPassed:   []string{idA},
			wantRejected: []string{"channel:model-b"},
		},
		{
			name:    "二次抓取缺模型必须 fail-closed",
			records: base,
			refetch: func(context.Context) ([]model.ChannelOfficialPricingRecord, error) {
				return cloneVerifyRecords(base)[:1], nil
			},
			wantPassed:   []string{idA},
			wantRejected: []string{"catalog:model-b"},
		},
		{
			name:    "抓取失败必须全部拒绝",
			records: base,
			refetch: func(context.Context) ([]model.ChannelOfficialPricingRecord, error) {
				return nil, errors.New("upstream 503")
			},
			wantRejected: []string{"catalog:model-a", "catalog:model-b"},
		},
		{
			name:         "未配置回查函数必须全部拒绝",
			records:      base,
			refetch:      nil,
			wantRejected: []string{"catalog:model-a", "catalog:model-b"},
		},
		{
			name:    "元数据变化但价格一致不得误判",
			records: base,
			refetch: func(context.Context) ([]model.ChannelOfficialPricingRecord, error) {
				fresh := cloneVerifyRecords(base)
				fresh[0].Source = "refreshed"
				fresh[0].FetchedAt = 999
				return fresh, nil
			},
			wantPassed: []string{idA, idB},
		},
		{
			name:    "单位变化必须拒绝",
			records: base,
			refetch: func(context.Context) ([]model.ChannelOfficialPricingRecord, error) {
				fresh := cloneVerifyRecords(base)
				fresh[0] = mutateVerifyRecord(fresh[0], func(n *model.ChannelOfficialPricing) {
					n.Unit = "per_second"
				})
				return fresh, nil
			},
			wantPassed:   []string{idB},
			wantRejected: []string{"official:model-a"},
		},
		{
			name:    "表达式变化必须拒绝",
			records: base,
			refetch: func(context.Context) ([]model.ChannelOfficialPricingRecord, error) {
				fresh := cloneVerifyRecords(base)
				fresh[0] = mutateVerifyRecord(fresh[0], func(n *model.ChannelOfficialPricing) {
					n.BillingExpr = "max(input*5,output*10)"
					n.Tiers = nil
				})
				return fresh, nil
			},
			wantPassed:   []string{idB},
			wantRejected: []string{"official:model-a"},
		},
		{
			name:       "无价格占位行原样通过",
			records:    []model.ChannelOfficialPricingRecord{{ChannelId: 42, Provider: "test", ModelName: "model-review"}},
			refetch:    func(context.Context) ([]model.ChannelOfficialPricingRecord, error) { return nil, nil },
			wantPassed: []string{"42|test|||model-review"},
		},
		{
			name:    "超时必须全部拒绝",
			records: base,
			refetch: func(ctx context.Context) ([]model.ChannelOfficialPricingRecord, error) {
				<-ctx.Done()
				return nil, ctx.Err()
			},
			wantRejected: []string{"catalog:model-a", "catalog:model-b"},
		},
		{
			name: "NormalizedPricing 非法 JSON 必须拒绝",
			records: []model.ChannelOfficialPricingRecord{{
				ChannelId: 42, Provider: "test", ModelName: "malformed",
				NormalizedPricing: `{"tiers":[`,
			}},
			refetch:      func(context.Context) ([]model.ChannelOfficialPricingRecord, error) { return nil, nil },
			wantRejected: []string{"catalog:malformed"},
		},
		{
			name:    "回查记录非法 JSON 必须拒绝对应候选",
			records: base[:1],
			refetch: func(context.Context) ([]model.ChannelOfficialPricingRecord, error) {
				fresh := cloneVerifyRecords(base[:1])
				fresh[0].NormalizedPricing = `{"tiers":[`
				return fresh, nil
			},
			wantRejected: []string{"catalog:model-a"},
		},
		{
			name: "重复身份必须全部拒绝",
			records: []model.ChannelOfficialPricingRecord{
				verifyTestRecord("model-a", 5, 25),
				verifyTestRecord("model-a", 5, 25),
			},
			refetch: func(context.Context) ([]model.ChannelOfficialPricingRecord, error) {
				return []model.ChannelOfficialPricingRecord{verifyTestRecord("model-a", 5, 25)}, nil
			},
			wantRejected: []string{"catalog:model-a", "catalog:model-a"},
		},
		{
			name:    "回查额外记录不得误判",
			records: base[:1],
			refetch: func(context.Context) ([]model.ChannelOfficialPricingRecord, error) {
				return cloneVerifyRecords(base), nil
			},
			wantPassed: []string{idA},
		},
		{
			name: "含分隔符的身份不得碰撞",
			records: []model.ChannelOfficialPricingRecord{
				func() model.ChannelOfficialPricingRecord {
					r := verifyTestRecord("model-a", 5, 25)
					r.Provider = "a|b"
					return r
				}(),
				func() model.ChannelOfficialPricingRecord {
					r := verifyTestRecord("model-b", 3, 15)
					r.Provider = "a"
					r.Region = "b"
					return r
				}(),
			},
			refetch: func(context.Context) ([]model.ChannelOfficialPricingRecord, error) {
				first := verifyTestRecord("model-a", 5, 25)
				first.Provider = "a|b"
				second := verifyTestRecord("model-b", 3, 15)
				second.Provider = "a"
				second.Region = "b"
				return []model.ChannelOfficialPricingRecord{first, second}, nil
			},
			wantPassed: []string{"42|a%7Cb|||model-a", "42|a|b||model-b"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			report := VerifyPricingRecordsBeforeWrite(ctx, 42, tc.records, tc.refetch)
			require.ElementsMatch(t, tc.wantPassed, report.Passed)
			require.ElementsMatch(t, tc.wantRejected, testVerifyRejectKinds(report), "拒绝原因必须精确到模型与来源")

			passed := report.PassedRecords(tc.records)
			require.Len(t, passed, len(tc.wantPassed))
			for _, record := range passed {
				require.Contains(t, tc.wantPassed, pricingWriteIdentity(record))
			}
		})
	}
}

// TestVerifyPricingRecordsBeforeWriteIsIdempotent 验证同一份输入重复验证产生
// 相同的写入决策，避免二次验证本身引入不确定性。
func TestVerifyPricingRecordsBeforeWriteIsIdempotent(t *testing.T) {
	records := []model.ChannelOfficialPricingRecord{verifyTestRecord("model-a", 5, 25)}
	refetch := func(context.Context) ([]model.ChannelOfficialPricingRecord, error) {
		return cloneVerifyRecords(records), nil
	}
	first := VerifyPricingRecordsBeforeWrite(context.Background(), 7, records, refetch)
	second := VerifyPricingRecordsBeforeWrite(context.Background(), 7, records, refetch)
	require.ElementsMatch(t, first.Passed, second.Passed)
	require.ElementsMatch(t, testVerifyRejectKinds(first), testVerifyRejectKinds(second))
	require.Empty(t, first.Rejected)
}

// TestVerifyPricingRecordsBeforeWriteScopeSeparation 验证官方价和渠道价分别
// 比对：只改渠道价的折扣比例不得被误判为官方价变化。
func TestVerifyPricingRecordsBeforeWriteScopeSeparation(t *testing.T) {
	record := verifyTestRecord("model-a", 5, 25)
	discount := 0.8
	record = mutateVerifyRecord(record, func(n *model.ChannelOfficialPricing) { n.DiscountRatio = &discount })
	fresh := cloneVerifyRecords([]model.ChannelOfficialPricingRecord{record})
	newDiscount := 0.7
	fresh[0] = mutateVerifyRecord(fresh[0], func(n *model.ChannelOfficialPricing) { n.DiscountRatio = &newDiscount })

	report := VerifyPricingRecordsBeforeWrite(context.Background(), 7,
		[]model.ChannelOfficialPricingRecord{record},
		func(context.Context) ([]model.ChannelOfficialPricingRecord, error) { return fresh, nil })
	require.Equal(t, []string{"channel:model-a"}, testVerifyRejectKinds(report))
	require.True(t, strings.Contains(report.Rejected[0].Reason, "channel"))
}

// TestVerifyAndFilterPricingRecordsDropsRejectedRows 验证统一闸门不只产出报告，
// 还真的把不通过的记录从待落库列表里剔除——这是"确认无误后再正式更新"的落点。
func TestVerifyAndFilterPricingRecordsDropsRejectedRows(t *testing.T) {
	records := []model.ChannelOfficialPricingRecord{
		verifyTestRecord("stable", 5, 25),
		verifyTestRecord("drifting", 3, 15),
	}
	fresh := cloneVerifyRecords(records)
	fresh[1] = mutateVerifyRecord(fresh[1], func(n *model.ChannelOfficialPricing) {
		n.Tiers[0].InputPerMillionUSD = verifyMoneyPtr(model.MoneyFromFloat(9))
	})
	passed := VerifyAndFilterPricingRecords(context.Background(), 42, records,
		func(context.Context) ([]model.ChannelOfficialPricingRecord, error) { return fresh, nil })
	require.Len(t, passed, 1)
	require.Equal(t, "stable", passed[0].ModelName)
}

// TestVerifyAndFilterPricingRecordsSkipsRefetchForEmptyBatch 空批次不应触发
// 一次无意义的重抓，避免定时任务在无可写记录时制造多余上游压力。
func TestVerifyAndFilterPricingRecordsSkipsRefetchForEmptyBatch(t *testing.T) {
	called := false
	passed := VerifyAndFilterPricingRecords(context.Background(), 42, nil,
		func(context.Context) ([]model.ChannelOfficialPricingRecord, error) {
			called = true
			return nil, nil
		})
	require.False(t, called)
	require.Empty(t, passed)
}

// TestVerifyAndFilterPricingRecordsSkipsRefetchWhenUnchanged 固定"发现变化才
// 二次验证"的契约：价格与已存快照一致时不得重抓上游，避免每次轮询都把上游
// 流量翻倍，也避免一次瞬时读失败打断本来无需变更的同步。
func TestVerifyAndFilterPricingRecordsSkipsRefetchWhenUnchanged(t *testing.T) {
	setupBatchPricingDB(t)
	records := []model.ChannelOfficialPricingRecord{verifyTestRecord("model-a", 5, 25)}
	records[0].ChannelId = 1
	_, err := model.UpsertChannelOfficialPricing(records)
	require.NoError(t, err)

	called := false
	passed := VerifyAndFilterPricingRecords(context.Background(), 1, records,
		func(context.Context) ([]model.ChannelOfficialPricingRecord, error) {
			called = true
			return nil, errors.New("must not be called")
		})
	require.False(t, called)
	require.Len(t, passed, 1)
	require.Equal(t, "model-a", passed[0].ModelName)
}

// TestVerifyAndFilterPricingRecordsVerifiesWhenChanged 固定相反分支：只要任一
// 行的可计费价格发生变化，就必须走回查闸门，并且拒绝不一致的行。
func TestVerifyAndFilterPricingRecordsVerifiesWhenChanged(t *testing.T) {
	setupBatchPricingDB(t)
	stored := []model.ChannelOfficialPricingRecord{verifyTestRecord("model-a", 5, 25)}
	stored[0].ChannelId = 1
	_, err := model.UpsertChannelOfficialPricing(stored)
	require.NoError(t, err)

	candidate := verifyTestRecord("model-a", 6, 25)
	candidate.ChannelId = 1
	called := false
	passed := VerifyAndFilterPricingRecords(context.Background(), 1, []model.ChannelOfficialPricingRecord{candidate},
		func(context.Context) ([]model.ChannelOfficialPricingRecord, error) {
			called = true
			return stored, nil
		})
	require.True(t, called, "a changed price must trigger the second verification")
	require.Empty(t, passed, "a row that disagrees with the fresh fetch must not be written")
}

// TestVerifyPricingRecordsBeforeWriteRejectsCanceledContext 固定 ctx 已取消时
// 即使回查函数错误地忽略取消信号，也不得放行任何价格。
func TestVerifyPricingRecordsBeforeWriteRejectsCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	records := []model.ChannelOfficialPricingRecord{verifyTestRecord("model-a", 5, 25)}
	report := VerifyPricingRecordsBeforeWrite(ctx, 42, records,
		func(context.Context) ([]model.ChannelOfficialPricingRecord, error) {
			return cloneVerifyRecords(records), nil
		})
	require.Empty(t, report.Passed)
	require.Equal(t, []string{"catalog:model-a"}, testVerifyRejectKinds(report))
	require.Contains(t, report.Rejected[0].Reason, "canceled")
}

// TestVerifyAndFilterPricingRecordsRejectsMalformedJSON 固定"无已存快照 + 非法
// JSON"也必须走闸门并被拒绝，防止解析失败被误当作无价格占位而静默落库。
func TestVerifyAndFilterPricingRecordsRejectsMalformedJSON(t *testing.T) {
	setupBatchPricingDB(t)
	records := []model.ChannelOfficialPricingRecord{{
		ChannelId: 42, Provider: "test", ModelName: "malformed",
		NormalizedPricing: `{"tiers":[`,
	}}
	called := false
	passed := VerifyAndFilterPricingRecords(context.Background(), 42, records,
		func(context.Context) ([]model.ChannelOfficialPricingRecord, error) {
			called = true
			return nil, nil
		})
	require.True(t, called, "malformed pricing must trigger the second verification")
	require.Empty(t, passed)
}

// verifyRawComponentRecord 构造一条带 raw_components 汇率审计戳的记录，
// 形状与 Bailian 官网页解析产物一致（fx_timestamp/effective_at=抓取时刻）。
func verifyRawComponentRecord(name string, amount model.Money, fxStamp int64) model.ChannelOfficialPricingRecord {
	normalized := model.ChannelOfficialPricing{
		Unit: "per_second",
		Tiers: []model.ChannelPricingTier{{
			RangeName:  "Default",
			PerUnitUSD: verifyMoneyPtr(model.MoneyFromFloat(0.00003293413173652695)),
			Unit:       "per_second",
			RawComponents: []model.ChannelPricingRawComponent{{
				Type: "asr_input_token", RawAmount: amount, RawCurrency: "CNY",
				RawUnit: "每秒", NormalizedUSD: model.MoneyFromFloat(0.00003293413173652695),
				FXRate: 6.68, FXTimestamp: fxStamp, PriceSource: "bailian-channel",
				EffectiveAt: fxStamp,
			}},
		}},
	}
	raw, _ := json.Marshal(normalized)
	return model.ChannelOfficialPricingRecord{
		ChannelId: 1403, Provider: "uterbailian", ModelName: name,
		NormalizedPricing: string(raw),
	}
}

// TestVerifyPricingRecordsFetchTimestampsDoNotDriftFingerprint 复现 2026-12
// Bailian 渠道 1403 事故根因：抓取时刻戳（fx_timestamp/effective_at）进入指纹
// 导致两次抓取全量记录被误判为价格变化，二次验证永久 fail-closed、同步零写入。
// 指纹必须只反映价格语义：仅时刻戳不同 → 通过；原始金额不同 → 仍然拒绝。
func TestVerifyPricingRecordsFetchTimestampsDoNotDriftFingerprint(t *testing.T) {
	base := verifyRawComponentRecord("fun-asr", model.MoneyFromFloat(0.00022), 1796190079)
	drifted := verifyRawComponentRecord("fun-asr", model.MoneyFromFloat(0.00022), 1796190102)

	baseFp, hasPrice, err := pricingWriteFingerprintOf(base)
	require.NoError(t, err)
	require.True(t, hasPrice)
	driftFp, _, err := pricingWriteFingerprintOf(drifted)
	require.NoError(t, err)
	require.Equal(t, baseFp, driftFp, "fetch-time stamps must not enter the price fingerprint")

	records := []model.ChannelOfficialPricingRecord{base}
	report := VerifyPricingRecordsBeforeWrite(context.Background(), 1403, records,
		func(context.Context) ([]model.ChannelOfficialPricingRecord, error) {
			return []model.ChannelOfficialPricingRecord{drifted}, nil
		})
	require.Empty(t, report.Rejected)
	require.Equal(t, []string{pricingWriteIdentity(base)}, report.Passed)

	changed := verifyRawComponentRecord("fun-asr", model.MoneyFromFloat(0.00024), 1796190102)
	amountFp, _, err := pricingWriteFingerprintOf(changed)
	require.NoError(t, err)
	require.NotEqual(t, baseFp.Official, amountFp.Official, "real price changes must stay visible")

	report = VerifyPricingRecordsBeforeWrite(context.Background(), 1403, records,
		func(context.Context) ([]model.ChannelOfficialPricingRecord, error) {
			return []model.ChannelOfficialPricingRecord{changed}, nil
		})
	require.Empty(t, report.Passed)
	require.Equal(t, []string{"official:fun-asr"}, testVerifyRejectKinds(report))
}

// TestVerifyPricingRecordsMultiGroupConditionKeyIsIdentity 复现 2026-12-11 创建
// 优特-Router(2001) 的真实根因：全量镜像为同一模型的每个真实结算组各写一行，
// 但验证身份不含 ConditionKey，142/184 条多分组行被判为 duplicate identity
// 全部 fail-closed 拒绝，44 个多分组模型整批缺价、渠道停在 PENDING。
// 修复后：同模型不同 ConditionKey 是独立身份，各自通过；其中一行的价格被
// 篡改时只拒绝那一行，不牵连同模型的其他分组；无 ConditionKey 的历史行身份
// 与修复前逐字节一致（回归保护）。
func TestVerifyPricingRecordsMultiGroupConditionKeyIsIdentity(t *testing.T) {
	baseDefault := verifyTestRecord("claude-fable-5", 5, 25)
	baseDefault.Provider = "uterroute"
	baseGroup := baseDefault
	baseGroup.ConditionKey = model.UpstreamGroupConditionKey("claude")

	// 无分组历史身份必须与修复前完全一致（五段、末尾无额外分隔符）。
	require.Equal(t, "42|uterroute|||claude-fable-5", pricingWriteIdentity(baseDefault))
	require.NotEqual(t, pricingWriteIdentity(baseDefault), pricingWriteIdentity(baseGroup),
		"multi-group rows must have distinct verification identities")

	records := []model.ChannelOfficialPricingRecord{baseDefault, baseGroup}
	report := VerifyPricingRecordsBeforeWrite(context.Background(), 2001, records,
		func(context.Context) ([]model.ChannelOfficialPricingRecord, error) {
			return []model.ChannelOfficialPricingRecord{baseDefault, baseGroup}, nil
		})
	require.Empty(t, report.Rejected, "distinct group identities must not be rejected as duplicates")
	require.Len(t, report.Passed, 2)

	// 只篡改一个分组的价格：只拒绝那一行，另一个分组照常落库。
	tamperedGroup := mutateVerifyRecord(baseGroup, func(n *model.ChannelOfficialPricing) {
		if n.ChannelPrice != nil && n.ChannelPrice.InputPerMillionUSD != nil {
			n.ChannelPrice.InputPerMillionUSD = verifyMoneyPtr(model.MoneyFromFloat(9))
		}
	})
	report = VerifyPricingRecordsBeforeWrite(context.Background(), 2001, records,
		func(context.Context) ([]model.ChannelOfficialPricingRecord, error) {
			return []model.ChannelOfficialPricingRecord{baseDefault, tamperedGroup}, nil
		})
	require.Len(t, report.Passed, 1)
	require.Equal(t, []string{pricingWriteIdentity(baseDefault)}, report.Passed)
	require.Len(t, report.Rejected, 1)
	require.Equal(t, pricingWriteIdentity(baseGroup), report.Rejected[0].Identity)
}
