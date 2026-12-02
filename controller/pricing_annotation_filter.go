package controller

import (
	"sort"
	"strconv"
	"strings"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// channelAnnotationSet is the set of models that carry any of the three
// disqualifying annotations on ONE channel: substituted, no official price,
// no channel price. Names are normalized with the same trim used by the
// channel picker so a priced row and a charge fact bind to the same model.
type channelAnnotationSet map[string]struct{}

// annotateModel records one annotated model name. Empty names are ignored so a
// broken log/price row can never mark every model as annotated.
func (s channelAnnotationSet) annotateModel(raw string) {
	name := strings.TrimSpace(raw)
	if name == "" {
		return
	}
	s[name] = struct{}{}
}

func (s channelAnnotationSet) has(raw string) bool {
	_, ok := s[strings.TrimSpace(raw)]
	return ok
}

// pricingAnnotations is the plaza-wide view: channel ID -> annotated model set.
// It is built from the same two authoritative sources the channel picker uses,
// so the plaza can never show a model that the wizard has already disqualified.
type pricingAnnotations map[int]channelAnnotationSet

// addSubstitution records the ANNOTATION SUBJECT of a substitution fact. The
// subject is always the requested (sold) model, never the returned target:
// A->B annotates A, C->B annotates C, and a B->B call annotates nobody.
func (pa pricingAnnotations) addSubstitution(channelID int, fact model.ResponseModelFact) {
	if channelID <= 0 || !model.ResponseModelSubstituted(fact) {
		return
	}
	subject := strings.TrimSpace(fact.RequestedModel)
	if subject == "" {
		return
	}
	set := pa[channelID]
	if set == nil {
		set = channelAnnotationSet{}
		pa[channelID] = set
	}
	set.annotateModel(subject)
}

// addPricingRow records price-absence annotations for one channel/model row.
// Only positively confirmed absences count; a transient lookup failure leaves
// the model unannotated (fail-closed toward showing the normal price).
func (pa pricingAnnotations) addPricingRow(channelID int, row model.ChannelModelPricing) {
	if channelID <= 0 || strings.TrimSpace(row.NormalizedPricing) == "" {
		return
	}
	var official model.ChannelOfficialPricing
	if err := common.UnmarshalJsonStr(row.NormalizedPricing, &official); err != nil {
		return
	}
	if len(channelPricingAnomalies(row, &official)) == 0 {
		return
	}
	set := pa[channelID]
	if set == nil {
		set = channelAnnotationSet{}
		pa[channelID] = set
	}
	set.annotateModel(row.ModelName)
}

// loadPricingAnnotations builds the annotation view for the given channel IDs
// with two bulk queries instead of one query per channel. Both sources are
// best-effort: a storage failure degrades to "no annotation" so a transient
// error can never blank the plaza.
func loadPricingAnnotations(channelIDs []int) pricingAnnotations {
	result := pricingAnnotations{}
	if len(channelIDs) == 0 {
		return result
	}
	ids := make([]int, 0, len(channelIDs))
	seenID := map[int]struct{}{}
	for _, id := range channelIDs {
		if id <= 0 {
			continue
		}
		if _, ok := seenID[id]; ok {
			continue
		}
		seenID[id] = struct{}{}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return result
	}

	// 1) Substitution facts from the consume logs of these channels.
	if model.LOG_DB != nil {
		var logs []model.Log
		if err := model.LOG_DB.Where("channel_id IN ? AND type = ?", ids, model.LogTypeConsume).
			Order("id desc").Limit(5000).Find(&logs).Error; err == nil {
			for _, entry := range logs {
				var envelope struct {
					ResponseModel *model.ResponseModelFact `json:"response_model"`
				}
				if common.UnmarshalJsonStr(entry.Other, &envelope) != nil || envelope.ResponseModel == nil {
					continue
				}
				result.addSubstitution(entry.ChannelId, *envelope.ResponseModel)
			}
		}
	}

	// 2) Confirmed price absences from these channels' pricing rows.
	if model.DB != nil {
		var rows []model.ChannelModelPricing
		if err := model.DB.Where("channel_id IN ?", ids).Find(&rows).Error; err == nil {
			for _, row := range rows {
				result.addPricingRow(row.ChannelId, row)
			}
		}
	}
	return result
}

// filterPricingByAnnotations removes, per channel, every model carrying an
// annotation for THAT channel. A model stays visible as long as at least one
// of its serving channels has no annotation for it. All channel-indexed maps
// and slices are pruned consistently so the plaza never displays a price for a
// channel/model pair that was disqualified.
//
// The function is pure so the contract is unit-testable without a database.
func filterPricingByAnnotations(pricing []model.Pricing, annotations pricingAnnotations) []model.Pricing {
	if len(pricing) == 0 || len(annotations) == 0 {
		return pricing
	}
	filtered := make([]model.Pricing, 0, len(pricing))
	for _, item := range pricing {
		keptIDs := make([]int, 0, len(item.ChannelIDs))
		for _, id := range item.ChannelIDs {
			if set := annotations[id]; set != nil && set.has(item.ModelName) {
				continue
			}
			keptIDs = append(keptIDs, id)
		}
		// A model with no channel ID list has no per-channel annotation scope.
		// Keep it: pruning it would hide globally priced models the wizard
		// never bound to a channel.
		if len(item.ChannelIDs) > 0 && len(keptIDs) == 0 {
			continue
		}
		item.ChannelIDs = keptIDs

		// Keep display names aligned with the surviving channel IDs. Name-based
		// fields are legacy but must not advertise a disqualified channel.
		keptNames := make([]string, 0, len(item.Channels))
		for _, name := range item.Channels {
			keptNames = append(keptNames, name)
		}
		if len(item.ChannelIDs) > 0 {
			keptNames = keptNames[:0]
			for _, name := range item.Channels {
				for _, id := range keptIDs {
					if channelNameMatchesPricingID(name, id, item) {
						keptNames = append(keptNames, name)
						break
					}
				}
			}
		}
		item.Channels = keptNames

		item.ChannelPricesByID = filterChannelPriceMapByIDs(item.ChannelPricesByID, keptIDs)
		item.ChannelPricesByIdentity = filterChannelPriceIdentityByIDs(item.ChannelPricesByIdentity, keptIDs)
		filtered = append(filtered, item)
	}
	return filtered
}

// channelNameMatchesPricingID resolves a legacy display channel name to an ID
// using the surviving ID-indexed price map. Names are mutable, so this is only
// a best-effort alignment; the authoritative scope is always ChannelIDs.
func channelNameMatchesPricingID(name string, id int, item model.Pricing) bool {
	if entry, ok := item.ChannelPricesByID[strconv.Itoa(id)]; ok && entry.Name == name {
		return true
	}
	for _, entry := range item.ChannelPricesByIdentity {
		if entry.ChannelID == id && entry.Name == name {
			return true
		}
	}
	return false
}

func filterChannelPriceMapByIDs(prices map[string]model.PricingChannelPrice, keptIDs []int) map[string]model.PricingChannelPrice {
	if len(prices) == 0 {
		return prices
	}
	keep := make(map[int]struct{}, len(keptIDs))
	for _, id := range keptIDs {
		keep[id] = struct{}{}
	}
	result := make(map[string]model.PricingChannelPrice, len(prices))
	for key, price := range prices {
		if _, ok := keep[price.ChannelID]; ok {
			result[key] = price
			continue
		}
		if id, err := strconv.Atoi(key); err == nil {
			if _, ok := keep[id]; ok {
				result[key] = price
			}
		}
	}
	return result
}

func filterChannelPriceIdentityByIDs(prices map[string]model.PricingChannelPrice, keptIDs []int) map[string]model.PricingChannelPrice {
	if len(prices) == 0 {
		return prices
	}
	keep := make(map[int]struct{}, len(keptIDs))
	for _, id := range keptIDs {
		keep[id] = struct{}{}
	}
	result := make(map[string]model.PricingChannelPrice, len(prices))
	for key, price := range prices {
		if _, ok := keep[price.ChannelID]; ok {
			result[key] = price
		}
	}
	return result
}

// collectPricingChannelIDs gathers the distinct channel IDs that currently
// serve any model in the plaza. Only these channels need an annotation lookup.
func collectPricingChannelIDs(pricing []model.Pricing) []int {
	seen := map[int]struct{}{}
	ids := make([]int, 0)
	for _, item := range pricing {
		for _, id := range item.ChannelIDs {
			if id <= 0 {
				continue
			}
			if _, ok := seen[id]; ok {
				continue
			}
			seen[id] = struct{}{}
			ids = append(ids, id)
		}
	}
	return ids
}

// sortedChannelIDs is a small helper for deterministic tests/callers.
func sortedChannelIDs(annotations pricingAnnotations) []int {
	ids := make([]int, 0, len(annotations))
	for id := range annotations {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	return ids
}
