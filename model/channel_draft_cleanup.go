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
package model

import (
	"time"
)

// DraftChannelMaxAge is how long an abandoned create-wizard draft survives.
const DraftChannelMaxAge = 24 * time.Hour

// IsExpiredDraftChannel reports whether a channel is a draft older than the
// cutoff. Disabled ordinary channels are never selected. The cutoff is derived
// from the last activity when a heartbeat exists, so an actively edited draft
// is not reclaimed merely because it was created long ago.
func IsExpiredDraftChannel(channel Channel, cutoff int64) bool {
	if channel.Status != 0 || !channel.GetOtherSettings().Draft {
		return false
	}
	lastActive := channel.GetOtherSettings().DraftLastActiveAt
	reference := channel.CreatedTime
	if lastActive > reference {
		reference = lastActive
	}
	return reference > 0 && reference < cutoff
}

// draftHasProtectedWork reports whether cleanup must leave an expired draft
// alone. An operator price, a pending human review or an in-flight task means
// the draft is still doing work; deleting it would silently drop that state.
func draftHasProtectedWork(channelID int) (bool, error) {
	var manualPrices int64
	if err := DB.Model(&ChannelModelPricing{}).
		Where("channel_id = ? AND pricing_owner = ? AND pricing_status = ?",
			channelID, ChannelPricingOwnerOperator, ChannelPricingStatusConfigured).
		Count(&manualPrices).Error; err != nil {
		return false, err
	}
	if manualPrices > 0 {
		return true, nil
	}
	var pendingReviews int64
	if err := DB.Model(&ChannelPricingReview{}).
		Where("channel_id = ? AND status = ?", channelID, ChannelPricingReviewStatusPending).
		Count(&pendingReviews).Error; err != nil {
		return false, err
	}
	if pendingReviews > 0 {
		return true, nil
	}
	var activeTasks int64
	if err := DB.Model(&Task{}).
		Where("channel_id = ? AND status = ?", channelID, TaskStatusInProgress).
		Count(&activeTasks).Error; err != nil {
		return false, err
	}
	return activeTasks > 0, nil
}

// DeleteExpiredDraftChannels removes abandoned drafts. It only deletes channels
// that are disabled and still carry the draft flag, so a manually disabled
// production channel is never removed. Drafts with an operator price, a pending
// review or an active task are retained even when their creation time is old.
func DeleteExpiredDraftChannels(now time.Time) (int64, error) {
	cutoff := now.Add(-DraftChannelMaxAge).Unix()
	var channels []Channel
	if err := DB.Where("status = ?", 0).Find(&channels).Error; err != nil {
		return 0, err
	}
	ids := make([]int, 0)
	for _, channel := range channels {
		if !IsExpiredDraftChannel(channel, cutoff) {
			continue
		}
		protected, err := draftHasProtectedWork(channel.Id)
		if err != nil {
			return 0, err
		}
		if protected {
			continue
		}
		ids = append(ids, channel.Id)
	}
	if len(ids) == 0 {
		return 0, nil
	}
	return BatchDeleteChannels(ids)
}
