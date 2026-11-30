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
	"crypto/sha256"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// PricingVersionStage is the recoverable commit state of one channel's price
// version. A candidate is staged outside the write transaction so SQLite never
// holds a long lock while prices are fetched, derived or verified.
type PricingVersionStage string

const (
	PricingVersionStateActive  PricingVersionStage = "ACTIVE"
	PricingVersionStateFailed  PricingVersionStage = "FAILED"
	PricingVersionStateStaged  PricingVersionStage = "STAGED"
	pricingVersionStatePrefix                      = "UterRoutePricingVersion:"
	pricingVersionRequiredKeys                     = "official_price,upstream_discount,channel_price,sale_price,manual_price_protection,auto_verify,price_identity,billing_expr"
)

// PricingVersionCheck is one gate that must pass before a candidate version is
// allowed to activate.
type PricingVersionCheck struct {
	Name   string `json:"name"`
	Passed bool   `json:"passed"`
	Reason string `json:"reason,omitempty"`
}

// PricingVersionCandidate is a fully prepared, not yet active price version.
type PricingVersionCandidate struct {
	ChannelID  int                                  `json:"channel_id"`
	Version    string                               `json:"version"`
	Records    []model.ChannelOfficialPricingRecord `json:"records"`
	Checks     []PricingVersionCheck                `json:"checks"`
	PreparedAt int64                                `json:"prepared_at"`
}

// PricingVersionState is the durable, recoverable commit record for a channel.
type PricingVersionState struct {
	ChannelID     int                 `json:"channel_id"`
	Status        PricingVersionStage `json:"status"`
	ActiveVersion string              `json:"active_version,omitempty"`
	Candidate     string              `json:"candidate,omitempty"`
	LastError     string              `json:"last_error,omitempty"`
	UpdatedAt     int64               `json:"updated_at"`
}

func pricingVersionStateKey(channelID int) string {
	return fmt.Sprintf("%s%d", pricingVersionStatePrefix, channelID)
}

// LoadPricingVersionState returns the persisted commit state, or nil when the
// channel has never gone through a versioned commit.
func LoadPricingVersionState(channelID int) *PricingVersionState {
	if channelID <= 0 {
		return nil
	}
	raw := strings.TrimSpace(common.GetOption(pricingVersionStateKey(channelID)))
	if raw == "" {
		return nil
	}
	var state PricingVersionState
	if err := common.Unmarshal([]byte(raw), &state); err != nil {
		return nil
	}
	return &state
}

func stateString(state PricingVersionState) string {
	raw, err := common.Marshal(state)
	if err != nil {
		return ""
	}
	return string(raw)
}

func savePricingVersionState(tx *gorm.DB, state PricingVersionState) error {
	raw, err := common.Marshal(state)
	if err != nil {
		return err
	}
	if tx != nil {
		return model.UpdateOptionInTx(tx, pricingVersionStateKey(state.ChannelID), string(raw))
	}
	return model.UpdateOption(pricingVersionStateKey(state.ChannelID), string(raw))
}

// requiredPricingVersionChecks is the ordered list of gates the caller must
// prove before activation. All nine steps from the pricing contract are
// represented: official price, upstream discount, channel price, sale price,
// manual protection, auto verification, price identity, expression compile,
// and version generation (the last is computed here).
func requiredPricingVersionChecks() []string {
	return strings.Split(pricingVersionRequiredKeys, ",")
}

// candidateVersionID derives a deterministic version from the prepared rows.
func candidateVersionID(records []model.ChannelOfficialPricingRecord) string {
	parts := make([]string, 0, len(records))
	for _, record := range records {
		parts = append(parts, strings.Join([]string{
			record.Provider, record.ModelProvider, record.ModelName,
			record.Currency, record.NormalizedPricing, record.InternalPricing,
		}, "|"))
	}
	sort.Strings(parts)
	digest := sha256.Sum256([]byte(strings.Join(parts, "\n")))
	return fmt.Sprintf("%x", digest[:16])
}

// validatePricingVersionCandidate checks completeness and every gate.
func validatePricingVersionCandidate(candidate *PricingVersionCandidate) error {
	if candidate == nil || candidate.ChannelID <= 0 {
		return errors.New("pricing version candidate is invalid")
	}
	if len(candidate.Records) == 0 {
		return errors.New("pricing version candidate has no price rows")
	}
	passed := make(map[string]bool, len(candidate.Checks))
	for _, check := range candidate.Checks {
		if check.Passed {
			passed[check.Name] = true
		}
	}
	missing := make([]string, 0)
	for _, name := range requiredPricingVersionChecks() {
		if !passed[name] {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("incomplete pricing version: checks failed or missing: %s", strings.Join(missing, ","))
	}
	return nil
}

// ActivatePricingVersion promotes a fully prepared candidate in one short
// transaction. Preparing the candidate (all network, derivation and
// verification work) happens before this call, so the transaction only writes
// the final price rows and the durable commit state. A failure leaves the
// previously active version untouched.
func ActivatePricingVersion(candidate *PricingVersionCandidate) error {
	if err := validatePricingVersionCandidate(candidate); err != nil {
		markPricingVersionFailed(candidate, err)
		return err
	}
	version := strings.TrimSpace(candidate.Version)
	if version == "" {
		version = candidateVersionID(candidate.Records)
	}
	active := LoadPricingVersionState(candidate.ChannelID)
	if active != nil && active.Status == PricingVersionStateActive &&
		active.ActiveVersion == version {
		return nil // idempotent retry of the same logical version
	}
	state := PricingVersionState{
		ChannelID:     candidate.ChannelID,
		Status:        PricingVersionStateActive,
		ActiveVersion: version,
		UpdatedAt:     time.Now().Unix(),
	}
	stateRaw, err := common.Marshal(state)
	if err != nil {
		return err
	}
	err = model.DB.Transaction(func(tx *gorm.DB) error {
		if _, err := model.UpsertChannelOfficialPricingInTx(tx, candidate.Records); err != nil {
			return err
		}
		return model.UpdateOptionInTx(tx, pricingVersionStateKey(candidate.ChannelID), string(stateRaw))
	})
	if err != nil {
		markPricingVersionFailed(candidate, err)
		return err
	}
	// Publish the committed state to memory only after the transaction succeeds.
	if err := model.ApplyOptionMapValue(pricingVersionStateKey(candidate.ChannelID), string(stateRaw)); err != nil {
		common.SysError(common.LogText("publish pricing version state: channel_id=%d error=%v",
			candidate.ChannelID, err))
	}
	model.InvalidateChannelPricingWriteCaches(candidate.Records, candidate.ChannelID)
	return nil
}

func markPricingVersionFailed(candidate *PricingVersionCandidate, cause error) {
	if candidate == nil || candidate.ChannelID <= 0 {
		return
	}
	state := PricingVersionState{
		ChannelID: candidate.ChannelID,
		Status:    PricingVersionStateFailed,
		Candidate: candidate.Version,
		LastError: cause.Error(),
		UpdatedAt: time.Now().Unix(),
	}
	if err := savePricingVersionState(nil, state); err != nil {
		common.SysError(common.LogText("persist failed pricing version state: channel_id=%d error=%v",
			candidate.ChannelID, err))
	}
	if err := model.ApplyOptionMapValue(pricingVersionStateKey(candidate.ChannelID), stateString(state)); err != nil {
		common.SysError(common.LogText("publish failed pricing version state: channel_id=%d error=%v",
			candidate.ChannelID, err))
	}
}
