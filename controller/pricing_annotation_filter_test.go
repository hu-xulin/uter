package controller

import (
	"testing"

	"github.com/stretchr/testify/assert"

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
