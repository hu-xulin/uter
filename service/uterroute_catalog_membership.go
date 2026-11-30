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
	"strings"
	"time"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
)

// Catalog membership outcomes are deliberately distinct from price failures:
// a model that cannot be confirmed is not the same as a model the upstream
// explicitly delisted, and a failed sync must never be reported as a delist.
const (
	UterRouteCatalogConfirmed   = "confirmed"
	UterRouteCatalogDelisted    = "delisted"
	UterRouteCatalogNeedsReview = "needs_review"
	uterRouteCatalogMaxAge      = 48 * time.Hour
	uterRouteCatalogUnavailable = "CATALOG_UNAVAILABLE"
	uterRouteCatalogStale       = "CATALOG_STALE"
	uterRouteCatalogIncomplete  = "CATALOG_INCOMPLETE"
	uterRouteCatalogDelist      = "UPSTREAM_MODEL_DELISTED"
	uterRouteCatalogNotFound    = "CATALOG_MEMBER_NOT_FOUND"
	uterRouteCatalogUnresolved  = "REDIRECT_UNRESOLVED"
)

// UterRouteCatalogMembership is the verification result for one served name.
type UterRouteCatalogMembership struct {
	ServedModel     string `json:"served_model"`
	UpstreamModelID string `json:"upstream_model_id,omitempty"`
	Status          string `json:"status"`
	Reason          string `json:"reason,omitempty"`
}

// UterRouteCatalogVerification is the complete publish-time result. A
// non-empty Delisted list is an explicit upstream decision and blocks
// publishing. NeedsReview rows are unconfirmed and must be parked, never
// treated as a delist.
type UterRouteCatalogVerification struct {
	Results     []UterRouteCatalogMembership `json:"results"`
	Delisted    []string                     `json:"delisted,omitempty"`
	NeedsReview []string                     `json:"needs_review,omitempty"`
	Stale       bool                         `json:"stale"`
	Incomplete  bool                         `json:"incomplete"`
	Unavailable bool                         `json:"unavailable"`
}

// VerifyUterRouteCatalogMembership resolves each served request alias through
// model_mapping to its real upstream model ID and checks that identity against
// the latest persisted upstream catalogue. Request aliases and redirects are
// intentionally supported: the served name never has to appear in the
// catalogue, only the chain tail does.
func VerifyUterRouteCatalogMembership(channel *model.Channel, now time.Time) *UterRouteCatalogVerification {
	result := &UterRouteCatalogVerification{}
	if channel == nil || channel.Type != constant.ChannelTypeUterRoute {
		return result
	}
	selected := channel.GetModels()
	if len(selected) == 0 {
		return result
	}
	add := func(served, upstreamID, status, reason string) {
		result.Results = append(result.Results, UterRouteCatalogMembership{
			ServedModel: served, UpstreamModelID: upstreamID, Status: status, Reason: reason,
		})
		switch status {
		case UterRouteCatalogDelisted:
			result.Delisted = append(result.Delisted, served)
		case UterRouteCatalogNeedsReview:
			result.NeedsReview = append(result.NeedsReview, served)
		}
	}
	markAll := func(reason string) {
		for _, name := range selected {
			name = strings.TrimSpace(name)
			if name == "" {
				continue
			}
			add(name, "", UterRouteCatalogNeedsReview, reason)
		}
	}

	snapshot := LoadUterRouteUpstreamSnapshot()
	if snapshot == nil {
		// No usable catalogue: the network may have failed. Fail closed without
		// ever claiming the models were removed from the upstream.
		result.Unavailable = true
		markAll(uterRouteCatalogUnavailable)
		return result
	}
	if snapshot.FetchedAt.IsZero() || now.Sub(snapshot.FetchedAt) > uterRouteCatalogMaxAge {
		result.Stale = true
		markAll(uterRouteCatalogStale)
		return result
	}
	if len(snapshot.Models) == 0 {
		result.Incomplete = true
		markAll(uterRouteCatalogIncomplete)
		return result
	}

	byID := make(map[string]UpstreamModelRecord, len(snapshot.Models))
	for _, record := range snapshot.Models {
		if id := strings.TrimSpace(record.UpstreamModelID); id != "" {
			byID[id] = record
		}
	}
	excluded := make(map[string]bool, len(snapshot.ExcludedModels))
	for _, name := range snapshot.ExcludedModels {
		if name = strings.TrimSpace(name); name != "" {
			excluded[name] = true
		}
	}
	var mapping map[string]string
	if raw := strings.TrimSpace(channel.GetModelMapping()); raw != "" {
		_ = common.UnmarshalJsonStr(raw, &mapping)
	}
	for _, served := range selected {
		served = strings.TrimSpace(served)
		if served == "" {
			continue
		}
		upstreamID, cyclic := followUterRouteModelMapping(mapping, served)
		if cyclic || upstreamID == "" {
			add(served, "", UterRouteCatalogNeedsReview, uterRouteCatalogUnresolved)
			continue
		}
		if excluded[upstreamID] {
			add(served, upstreamID, UterRouteCatalogDelisted, uterRouteCatalogDelist)
			continue
		}
		if _, ok := byID[upstreamID]; !ok {
			// Absence from a snapshot that may be partial is not proof of a
			// delist. Keep the model in review instead of deleting its price.
			add(served, upstreamID, UterRouteCatalogNeedsReview, uterRouteCatalogNotFound)
			continue
		}
		add(served, upstreamID, UterRouteCatalogConfirmed, "")
	}
	return result
}
