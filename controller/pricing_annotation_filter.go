package controller

import (
	"sort"
	"strconv"
	"strings"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/service"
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

// addDeclaredServingModel records an upstream-document alias declaration. The
// annotated subject is the sold alias row: the upstream explicitly says that
// requests are forwarded to another model and billed at that model's price,
// so the alias must not appear as a separately purchasable card. Self-targets
// are ignored, and the caller applies this source only to external channels.
func (pa pricingAnnotations) addDeclaredServingModel(channelID int, row model.ChannelModelPricing) {
	if strings.TrimSpace(row.NormalizedPricing) == "" {
		return
	}
	var official model.ChannelOfficialPricing
	if common.UnmarshalJsonStr(row.NormalizedPricing, &official) != nil {
		return
	}
	pa.annotateDeclaredServingModel(channelID, row.ModelName, official.DeclaredServingModel)
}

// annotateDeclaredServingModel records one already-parsed alias fact. It is
// shared by the row parser and the cross-channel publisher so both paths use
// the identical subject/guard contract.
func (pa pricingAnnotations) annotateDeclaredServingModel(channelID int, alias, target string) {
	if channelID <= 0 {
		return
	}
	alias = strings.TrimSpace(alias)
	target = strings.TrimSpace(target)
	if alias == "" || target == "" || strings.EqualFold(alias, target) {
		return
	}
	set := pa[channelID]
	if set == nil {
		set = channelAnnotationSet{}
		pa[channelID] = set
	}
	set.annotateModel(alias)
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

	// Upstream-declared aliases are hidden on ALL EXTERNAL channels. A single
	// external channel capturing the upstream document is enough: the alias is
	// a property of the model, not of one channel's price row. Internal channels
	// keep their own cards, and an unavailable channel lookup fails closed
	// toward showing the model rather than guessing an identity.
	externalChannelIDs := map[int]struct{}{}
	declaredTargets := map[string]string{}
	conflictingDeclarations := map[string]struct{}{}
	channelLookupOK := false
	if model.DB != nil {
		var channels []model.Channel
		if err := model.DB.Where("id IN ?", ids).Find(&channels).Error; err == nil {
			channelLookupOK = true
			for i := range channels {
				if !service.IsInternalChannel(&channels[i]) {
					externalChannelIDs[channels[i].Id] = struct{}{}
				}
			}
		}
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
				if !channelLookupOK {
					continue
				}
				if _, external := externalChannelIDs[row.ChannelId]; !external {
					continue
				}
				alias := strings.TrimSpace(row.ModelName)
				if alias == "" || strings.TrimSpace(row.NormalizedPricing) == "" {
					continue
				}
				var official model.ChannelOfficialPricing
				if common.UnmarshalJsonStr(row.NormalizedPricing, &official) != nil {
					continue
				}
				target := strings.TrimSpace(official.DeclaredServingModel)
				if target == "" || strings.EqualFold(alias, target) {
					continue
				}
				if previous, ok := declaredTargets[alias]; ok && !strings.EqualFold(previous, target) {
					// Conflicting upstream declarations are not trustworthy;
					// fail closed and hide nothing for that alias.
					conflictingDeclarations[alias] = struct{}{}
					delete(declaredTargets, alias)
					continue
				}
				if _, conflict := conflictingDeclarations[alias]; conflict {
					continue
				}
				declaredTargets[alias] = target
			}
		}
	}

	// 3) Publish each confirmed declaration to every external channel. Without
	// this step a channel whose own sync has not yet captured the description
	// (for example Uter Route) would keep advertising a model that every other
	// external channel already forwards and bills under another name.
	if channelLookupOK {
		for alias, target := range declaredTargets {
			for channelID := range externalChannelIDs {
				result.annotateDeclaredServingModel(channelID, alias, target)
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
		// Channels and ChannelIDs are independent sorted sets, so positional
		// matching is unsafe; the ID->name index built by updatePricing is the
		// authoritative binding. The price-map lookup remains only as a
		// fallback for legacy callers that construct Pricing directly.
		keptNames := make([]string, 0, len(item.Channels))
		switch {
		case len(item.ChannelIDs) == 0:
			keptNames = append(keptNames, item.Channels...)
		case len(item.ChannelNamesByID) > 0:
			seenName := make(map[string]struct{}, len(keptIDs))
			for _, id := range keptIDs {
				name := strings.TrimSpace(item.ChannelNamesByID[id])
				if name == "" {
					continue
				}
				if _, duplicate := seenName[name]; duplicate {
					continue
				}
				seenName[name] = struct{}{}
				keptNames = append(keptNames, name)
			}
		default:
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
