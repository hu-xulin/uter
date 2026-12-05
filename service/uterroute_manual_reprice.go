package service

import (
	"errors"
	"strconv"
	"strings"

	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// channelOfficialPricingCommit is the persistence strategy used by the
// reprice pipeline. The default writes only price rows; a discount-group
// switch supplies a commit that also writes the group option in the same
// transaction.
type channelOfficialPricingCommit func(records []model.ChannelOfficialPricingRecord) (int, error)

// UpsertUterRouteChannelPricingAndReprice persists one channel's isolated
// UterRoute pricing rows and immediately flows any official/channel price
// change through to the sale price using the channel's configured rule.
//
// The manual panel sync must use this instead of a bare
// model.UpsertChannelOfficialPricing: writing new prices without repricing
// leaves the sale price stale, and the next scheduled sync sees
// before == after so it can never detect the change that just happened.
// Hand-edited prices are never overwritten (repriceChangedChannel keeps
// OverwriteManual false), and the call is a no-op without a configured rule.
func UpsertUterRouteChannelPricingAndReprice(
	channelID int,
	servedModels []string,
	records []model.ChannelOfficialPricingRecord,
) (written int, repriced int, err error) {
	return UpsertUterRouteChannelPricingAndRepriceWithCommit(
		channelID, servedModels, records, model.UpsertChannelOfficialPricing,
	)
}

// UpsertUterRouteChannelPricingAndRepriceWithCommit is the injectable form used
// by discount-group switches. Every price write — including a group switch —
// flows through the same detect/reprice/verify path.
func UpsertUterRouteChannelPricingAndRepriceWithCommit(
	channelID int,
	servedModels []string,
	records []model.ChannelOfficialPricingRecord,
	commit channelOfficialPricingCommit,
) (written int, repriced int, err error) {
	before := channelOfficialPriceSnapshot(channelID)
	written, err = commit(records)
	if err != nil {
		return written, 0, err
	}
	after := channelOfficialPriceSnapshot(channelID)
	changed := channelOfficialPriceChanged(before, after, servedModels)
	schedule, _ := ResolveChannelPricingSchedule(channelID)
	var repriceErr error
	repriced, repriceErr = repriceChangedChannel(channelID, changed, schedule)
	verifyResult := AutoVerifyChannelPricing(channelID)
	verifyFailure := ChannelPricingVerificationFailure(verifyResult, nil)
	if repriceErr != nil {
		RecordChannelSyncOutcome(channelID, "uterroute", common.GetTimestamp(), len(records), written, repriced, 0, "",
			errors.Join(repriceErr, verifyFailure), model.ChannelSyncTypePrices)
		return written, repriced, errors.Join(repriceErr, verifyFailure)
	}
	if verifyFailure != nil {
		RecordChannelSyncOutcome(channelID, "uterroute", common.GetTimestamp(), len(records), written, repriced, 0, "",
			verifyFailure, model.ChannelSyncTypePrices)
		return written, repriced, verifyFailure
	}
	RecordChannelSyncOutcome(channelID, "uterroute", common.GetTimestamp(), len(records), written, repriced, 0, "", nil, model.ChannelSyncTypePrices)
	return written, repriced, nil
}

// CommitUterRoutePricingVersionAndReprice is the manual-sync entry point after
// P0-01: the version transaction is the SINGLE writer of price rows, ACTIVE
// state, catalogue binding and (optionally) the discount-group option. The old
// before/commit/after detect path is preserved — the before snapshot is taken
// before the version commit, the after snapshot after it — so sale-price rules
// still flow from the newly committed official/channel prices. A gate/CAS/
// database failure returns before any reprice or sync-outcome "success" write.
func CommitUterRoutePricingVersionAndReprice(
	channelID int,
	servedModels []string,
	snapshot *UpstreamSnapshot,
	records []model.ChannelOfficialPricingRecord,
	expectedBase string,
	extraOptions map[string]string,
	expectedIdentity string,
) (written int, repriced int, err error) {
	before := channelOfficialPriceSnapshot(channelID)
	if err := CommitUterRoutePricingVersionWithIdentity(
		channelID, snapshot, records, expectedBase, extraOptions, expectedIdentity,
	); err != nil {
		return 0, 0, err
	}
	written = len(records)
	after := channelOfficialPriceSnapshot(channelID)
	changed := channelOfficialPriceChanged(before, after, servedModels)
	schedule, _ := ResolveChannelPricingSchedule(channelID)
	var repriceErr error
	repriced, repriceErr = repriceChangedChannel(channelID, changed, schedule)
	verifyResult := AutoVerifyChannelPricing(channelID)
	verifyFailure := ChannelPricingVerificationFailure(verifyResult, nil)
	if repriceErr != nil {
		RecordChannelSyncOutcome(channelID, "uterroute", common.GetTimestamp(), len(records), written, repriced, 0, "",
			errors.Join(repriceErr, verifyFailure), model.ChannelSyncTypePrices)
		return written, repriced, errors.Join(repriceErr, verifyFailure)
	}
	if verifyFailure != nil {
		RecordChannelSyncOutcome(channelID, "uterroute", common.GetTimestamp(), len(records), written, repriced, 0, "",
			verifyFailure, model.ChannelSyncTypePrices)
		return written, repriced, verifyFailure
	}
	RecordChannelSyncOutcome(channelID, "uterroute", common.GetTimestamp(), len(records), written, repriced, 0, "", nil, model.ChannelSyncTypePrices)
	return written, repriced, nil
}

// CommitUterRouteDiscountGroupAndPricing stores the selected upstream billing
// group and the price rows derived from it in ONE database transaction. A
// failed price write rolls the group back to its previous value; a failed
// option write rolls the price rows back. The in-memory option map is updated
// only after the transaction commits.
func CommitUterRouteDiscountGroupAndPricing(
	channelID int,
	group string,
	records []model.ChannelOfficialPricingRecord,
) (int, error) {
	if channelID <= 0 {
		return 0, errors.New("channel id is required")
	}
	group = strings.TrimSpace(group)
	if group == "" {
		return 0, errors.New("discount group is required")
	}

	uterRouteDiscountGroupMu.Lock()
	defer uterRouteDiscountGroupMu.Unlock()

	// Perform the global-baseline read before the write transaction; the
	// cross-check cannot use the transaction's connection.
	model.ApplyOfficialCrossCheckForChannelPricing(records)
	written := 0
	encoded := ""
	err := model.DB.Transaction(func(tx *gorm.DB) error {
		groups := map[string]string{}
		raw := strings.TrimSpace(common.GetOption(UterRouteDiscountGroupOptionKey))
		if raw != "" {
			_ = common.UnmarshalJsonStr(raw, &groups)
		}
		groups[strconv.Itoa(channelID)] = group
		payload, err := common.Marshal(groups)
		if err != nil {
			return err
		}
		encoded = string(payload)
		if err := model.UpdateOptionInTx(tx, UterRouteDiscountGroupOptionKey, encoded); err != nil {
			return err
		}
		n, err := model.UpsertChannelOfficialPricingInTx(tx, records)
		written = n
		return err
	})
	if err != nil {
		return 0, err
	}
	if err := model.ApplyOptionMapValue(UterRouteDiscountGroupOptionKey, encoded); err != nil {
		return 0, err
	}
	model.InvalidateChannelPricingWriteCaches(records, channelID)
	return written, nil
}
