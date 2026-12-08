package controller

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// TestPricingAnnotationSubjectContract locks the plaza filter to the same
// three-part annotation contract as the wizard: A->B annotates A, C->B
// annotates C, and B->B annotates nobody even when B is the target of the
// other two facts. This is the plaza-side regression guard for the standard.
func TestPricingAnnotationSubjectContract(t *testing.T) {
	const (
		A = "gpt-6-luna"
		B = "gpt-6-sol"
		C = "gpt-6.1-terra"
	)
	pa := pricingAnnotations{}
	pa.addSubstitution(7, model.ResponseModelFact{RequestedModel: A, UpstreamModel: A, ReturnedModel: B})
	pa.addSubstitution(7, model.ResponseModelFact{RequestedModel: C, UpstreamModel: C, ReturnedModel: B})
	pa.addSubstitution(7, model.ResponseModelFact{RequestedModel: B, UpstreamModel: B, ReturnedModel: B})

	assert.True(t, pa[7].has(A), "A->B must annotate A")
	assert.True(t, pa[7].has(C), "C->B must annotate C")
	assert.False(t, pa[7].has(B), "B->B must not annotate B even though B is the target of A and C")
}

// TestFilterPricingByAnnotationsMatrix is the five-dimension contract matrix:
// annotation source (substituted / no official / no channel) × value shape
// (one channel annotated, another clean) × field linkage (ChannelIDs,
// Channels, ChannelPricesByID, ChannelPricesByIdentity) × state flow (all
// channels annotated => model removed) × end-to-end (no annotation => intact).
func TestFilterPricingByAnnotationsMatrix(t *testing.T) {
	const (
		A = "gpt-6-luna"
		B = "gpt-6-sol"
	)
	pricingWith := func(ids ...int) model.Pricing {
		p := model.Pricing{ModelName: A, ChannelIDs: ids}
		p.ChannelPricesByID = map[string]model.PricingChannelPrice{}
		for _, id := range ids {
			key := model.PricingChannelPrice{ChannelID: id, Name: "ch-" + string(rune('0'+id))}
			p.ChannelPricesByID[itoa(id)] = key
		}
		return p
	}

	cases := []struct {
		name        string
		pricing     []model.Pricing
		annotations pricingAnnotations
		wantLen     int
		wantIDs     []int
		wantNameLen int
	}{
		{
			name:        "no annotations leaves pricing intact",
			pricing:     []model.Pricing{pricingWith(1, 2)},
			annotations: pricingAnnotations{},
			wantLen:     1,
			wantIDs:     []int{1, 2},
			wantNameLen: 2,
		},
		{
			name:        "A annotated on channel 1 only: channel 1 pruned, channel 2 kept",
			pricing:     []model.Pricing{pricingWith(1, 2)},
			annotations: pricingAnnotations{1: channelAnnotationSet{A: {}}},
			wantLen:     1,
			wantIDs:     []int{2},
			wantNameLen: 1,
		},
		{
			name:    "A annotated on every serving channel: model removed",
			pricing: []model.Pricing{pricingWith(1, 2)},
			annotations: pricingAnnotations{
				1: channelAnnotationSet{A: {}},
				2: channelAnnotationSet{A: {}},
			},
			wantLen: 0,
		},
		{
			name:    "all three annotation sources remove their channel",
			pricing: []model.Pricing{pricingWith(1, 2, 3)},
			annotations: pricingAnnotations{
				1: channelAnnotationSet{A: {}}, // substituted
				2: channelAnnotationSet{A: {}}, // no official price
				3: channelAnnotationSet{A: {}}, // no channel price
			},
			wantLen: 0,
		},
		{
			name:        "model without channel IDs is never pruned",
			pricing:     []model.Pricing{{ModelName: A}},
			annotations: pricingAnnotations{1: channelAnnotationSet{A: {}}},
			wantLen:     1,
			wantIDs:     []int{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := filterPricingByAnnotations(tc.pricing, tc.annotations)
			assert.Len(t, got, tc.wantLen)
			if tc.wantLen == 0 {
				return
			}
			assert.Equal(t, tc.wantIDs, got[0].ChannelIDs)
			assert.Len(t, got[0].ChannelPricesByID, len(tc.wantIDs))
		})
	}

	// B as a substitution target must never be pruned from the plaza: only
	// A (the requested subject) is annotated, so B keeps every channel.
	pa := pricingAnnotations{}
	pa.addSubstitution(9, model.ResponseModelFact{RequestedModel: A, UpstreamModel: A, ReturnedModel: B})
	bPricing := model.Pricing{ModelName: B, ChannelIDs: []int{9}}
	got := filterPricingByAnnotations([]model.Pricing{bPricing}, pa)
	assert.Len(t, got, 1, "B must stay visible: it is the executed model, not the annotated subject")
	assert.Equal(t, []int{9}, got[0].ChannelIDs)
}

func TestPricingDeclaredServingAnnotationSubjectContract(t *testing.T) {
	pa := pricingAnnotations{}
	pa.addDeclaredServingModel(7, model.ChannelModelPricing{
		ModelName:         "gpt-6-luna",
		NormalizedPricing: `{"declared_serving_model":"gpt-6-sol"}`,
	})
	assert.True(t, pa[7].has("gpt-6-luna"), "the sold alias is the annotated subject")
	assert.False(t, pa[7].has("gpt-6-sol"), "the serving target must stay visible")

	pa.addDeclaredServingModel(8, model.ChannelModelPricing{
		ModelName:         "gpt-6-sol",
		NormalizedPricing: `{"declared_serving_model":"GPT-6-SOL"}`,
	})
	assert.False(t, pa[8].has("gpt-6-sol"), "a self-target is not an alias")

	pa.addDeclaredServingModel(9, model.ChannelModelPricing{
		ModelName:         "gpt-6-luna",
		NormalizedPricing: `{"declared_serving_model":""}`,
	})
	assert.False(t, pa[9].has("gpt-6-luna"), "an empty declaration must not hide a card")
}

func setupPricingAnnotationHandlerDB(t *testing.T) {
	t.Helper()
	db := setupModelListControllerTestDB(t)
	setOfficialReferenceProvidersForTest(t, nil, nil, nil)
	seedPresetRatioCache(t, modelsDevPresetID, map[string]map[string]float64{
		"annotation-subject": {"model_ratio": 1},
		"serving-target":     {"model_ratio": 2},
	})
	for _, ch := range []struct {
		id   int
		name string
	}{{916, "annotated-channel"}, {917, "clean-channel"}} {
		require.NoError(t, db.Create(&model.Channel{
			Id: ch.id, Type: 1, Name: ch.name, Status: common.ChannelStatusEnabled,
		}).Error)
	}
	require.NoError(t, db.Create(&model.User{
		Id: 916, Username: "annotation-user", Password: "password",
		Group: "default", Status: common.UserStatusEnabled,
	}).Error)
	for _, name := range []string{"annotation-subject", "serving-target"} {
		for _, channelID := range []int{916, 917} {
			require.NoError(t, db.Create(&model.Ability{
				Group: "default", Model: name, ChannelId: channelID, Enabled: true,
			}).Error)
		}
		require.NoError(t, db.Create(&model.Model{ModelName: name, Status: 1}).Error)
	}
	model.InvalidatePricingCache()
}

func pricingPayloadRow(t *testing.T, payload map[string]any, modelName string) (map[string]any, bool) {
	t.Helper()
	rows, ok := payload["data"].([]any)
	require.True(t, ok)
	for _, raw := range rows {
		row, ok := raw.(map[string]any)
		require.True(t, ok)
		if row["model_name"] == modelName {
			return row, true
		}
	}
	return nil, false
}

// TestGetPricingAppliesSubstitutionAnnotationPerChannel locks the end-to-end
// plaza contract: a consume-log substitution on ONE channel removes that
// channel from the sold model's card, while the clean channel and the executed
// target stay visible. The pure filter test alone cannot catch a broken loader
// or a handler that forgets to call it.
func TestGetPricingAppliesSubstitutionAnnotationPerChannel(t *testing.T) {
	setupPricingAnnotationHandlerDB(t)
	other, err := json.Marshal(map[string]any{
		"response_model": map[string]string{
			"requested_model": "annotation-subject",
			"upstream_model":  "annotation-subject",
			"returned_model":  "serving-target",
		},
	})
	require.NoError(t, err)
	require.NoError(t, model.DB.Create(&model.Log{
		Type: model.LogTypeConsume, ChannelId: 916,
		ModelName: "annotation-subject", Other: string(other),
	}).Error)
	model.InvalidatePricingCache()

	payload := decodePricingHandlerResponse(t, GetPricing, "/api/pricing")
	subject, ok := pricingPayloadRow(t, payload, "annotation-subject")
	require.True(t, ok)
	ids, ok := subject["channel_ids"].([]any)
	require.True(t, ok)
	require.Equal(t, []any{float64(917)}, ids, "the annotated channel must disappear from the sold model")
	names, ok := subject["channels"].([]any)
	require.True(t, ok)
	require.Equal(t, []any{"clean-channel"}, names, "legacy channel names must follow the surviving ID")
	if byID, ok := subject["channel_prices_by_id"].(map[string]any); ok {
		assert.NotContains(t, byID, "916")
		assert.Contains(t, byID, "917")
	}

	target, ok := pricingPayloadRow(t, payload, "serving-target")
	require.True(t, ok, "the executed model must stay visible")
	targetIDs, ok := target["channel_ids"].([]any)
	require.True(t, ok)
	assert.Len(t, targetIDs, 2, "the substitution target is never annotated")
}

// TestGetPricingAppliesMissingPriceAnnotationPerChannel covers the other two
// annotation sources together: a confirmed "no official price / no channel
// price" row hides that model on its channel, but never on a clean channel.
func TestGetPricingAppliesMissingPriceAnnotationPerChannel(t *testing.T) {
	setupPricingAnnotationHandlerDB(t)
	normalized := `{"source":"test-catalog","fetched_at":1000,"price_kind":"UNKNOWN","review_reasons":["catalog lists no price"]}`
	for _, channelID := range []int{916, 917} {
		require.NoError(t, model.DB.Create(&model.ChannelModelPricing{
			ChannelId: channelID, Provider: "test", ModelName: "annotation-subject",
			PricingSource: "bailian-channel", FetchedAt: 1000,
			NormalizedPricing: normalized,
		}).Error)
	}
	model.InvalidatePricingCache()

	payload := decodePricingHandlerResponse(t, GetPricing, "/api/pricing")
	_, ok := pricingPayloadRow(t, payload, "annotation-subject")
	assert.False(t, ok, "a model annotated on every serving channel must leave the plaza")
	target, ok := pricingPayloadRow(t, payload, "serving-target")
	require.True(t, ok, "the unannotated model must stay visible")
	targetIDs, ok := target["channel_ids"].([]any)
	require.True(t, ok)
	assert.Len(t, targetIDs, 2)
}

// TestGetPricingHidesDeclaredAliasOnExternalChannelsOnly locks the product
// scope chosen by the operator: one external channel capturing the upstream
// declaration hides the alias on EVERY external channel, while an internal
// channel keeps its own card. The declared target is never annotated.
func TestGetPricingHidesDeclaredAliasOnExternalChannelsOnly(t *testing.T) {
	setupPricingAnnotationHandlerDB(t)
	db := model.DB
	require.NoError(t, db.Create(&model.Channel{
		Id: 918, Type: 1, Name: "internal-channel", Group: "internal",
		Status: common.ChannelStatusEnabled,
	}).Error)
	for _, name := range []string{"annotation-subject", "serving-target"} {
		require.NoError(t, db.Create(&model.Ability{
			Group: "default", Model: name, ChannelId: 918, Enabled: true,
		}).Error)
	}

	// Only channel 916 captured the description. Channel 917 must still be
	// pruned: the alias is a model-level fact, not a per-channel price fact.
	normalized := `{"source":"test:/api/pricing","fetched_at":1000,"price_kind":"BILLING_EXPRESSION","declared_serving_model":"serving-target"}`
	require.NoError(t, db.Create(&model.ChannelModelPricing{
		ChannelId: 916, Provider: "test", ModelName: "annotation-subject",
		PricingSource: "test:/api/pricing", FetchedAt: 1000,
		NormalizedPricing: normalized,
	}).Error)
	model.InvalidatePricingCache()

	payload := decodePricingHandlerResponse(t, GetPricing, "/api/pricing")
	subject, ok := pricingPayloadRow(t, payload, "annotation-subject")
	require.True(t, ok, "the alias must remain visible on the internal channel")
	ids, ok := subject["channel_ids"].([]any)
	require.True(t, ok)
	require.Equal(t, []any{float64(918)}, ids)
	names, ok := subject["channels"].([]any)
	require.True(t, ok)
	require.Equal(t, []any{"internal-channel"}, names)

	target, ok := pricingPayloadRow(t, payload, "serving-target")
	require.True(t, ok)
	targetIDs, ok := target["channel_ids"].([]any)
	require.True(t, ok)
	assert.Len(t, targetIDs, 3, "the declared serving model must never be pruned")
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	buf := [20]byte{}
	pos := len(buf)
	for i > 0 {
		pos--
		buf[pos] = byte('0' + i%10)
		i /= 10
	}
	return string(buf[pos:])
}
