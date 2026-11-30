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
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/service"
)

// applyUterRouteCatalogPublishGate is the publish-time upstream membership
// check. An explicit upstream delist is final and refuses publishing. Every
// other unconfirmed state only parks the price in review; a failed sync or a
// stale/partial catalogue is never reported as a delist.
// It returns false when the handler must stop.
func applyUterRouteCatalogPublishGate(c *gin.Context, channel *model.Channel) bool {
	verification := service.VerifyUterRouteCatalogMembership(channel, time.Now())
	if len(verification.Delisted) > 0 {
		common.ApiErrorStatus(
			c,
			http.StatusOK,
			common.NewMessage("Upstream has delisted {{models}}; remove them before publishing",
				map[string]any{"models": strings.Join(verification.Delisted, "; ")}),
			gin.H{
				"code": "CHANNEL_DRAFT_UPSTREAM_MODEL_DELISTED",
				"data": gin.H{"models": verification.Delisted},
			},
		)
		return false
	}
	if len(verification.NeedsReview) > 0 {
		reasons := make(map[string]string, len(verification.NeedsReview))
		for _, result := range verification.Results {
			if result.Status == service.UterRouteCatalogNeedsReview {
				reasons[result.ServedModel] = result.Reason
			}
		}
		// A price version is only evidence of currency when it is bound to the
		// catalogue snapshot that produced it. Rows from an older directory are
		// parked in review rather than published under a fresh model identity.
		snapshot := service.LoadUterRouteUpstreamSnapshot()
		priceRows, listErr := model.ListChannelModelPricing(channel.Id)
		if listErr != nil {
			common.ApiError(c, listErr)
			return false
		}
		for _, row := range priceRows {
			if row.PricingStatus != model.ChannelPricingStatusConfigured {
				continue
			}
			if bindErr := service.VerifyPricingVersionCatalogBinding(
				channel.Id, snapshot, row.PricingVersion); bindErr != nil {
				name := strings.TrimSpace(row.ModelName)
				reasons[name] = "PRICE_VERSION_CATALOG_MISMATCH: " + bindErr.Error()
				verification.NeedsReview = append(verification.NeedsReview, name)
			}
		}
		for name, reason := range reasons {
			if _, err := model.MarkChannelPricingNeedsReviewForModels(
				channel.Id, []string{name}, reason); err != nil {
				common.ApiError(c, err)
				return false
			}
		}
		common.ApiErrorStatus(
			c,
			http.StatusOK,
			common.NewMessage("Upstream identity unconfirmed for {{models}}; prices moved to review",
				map[string]any{"models": strings.Join(verification.NeedsReview, "; ")}),
			gin.H{
				"code": "CHANNEL_DRAFT_CATALOG_UNCONFIRMED",
				"data": gin.H{"models": verification.NeedsReview, "reasons": reasons},
			},
		)
		return false
	}
	return true
}
