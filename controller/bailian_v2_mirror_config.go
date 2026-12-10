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
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"github.com/uter-ai/uter/bailianv2"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/service"
)

// This file provides the operator-facing write entrances for the two optional
// Bailian V2 layers (design §9 L4, §15.2 O1 L0b):
//   - L0b stores ONLY a credential reference name, never a secret value;
//   - L4 stores an explicit absolute amount or multiplier keyed by entry_id.
// Both are gated fail-closed and never modify the L1 mirror primitives.

// SetBailianV2BillingSource validates and persists an operator-managed billing
// fact-source reference. The request carries a reference name (an option key
// or environment variable name), NEVER a credential value. A value-shaped or
// placeholder input is rejected by the same gate used for display status.
func SetBailianV2BillingSource(c *gin.Context) {
	if model.DB == nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "database unavailable"})
		return
	}
	var req struct {
		CredentialRef string `json:"credential_ref"`
		Enabled       bool   `json:"enabled"`
		ChannelID     int    `json:"channel_id"`
		Note          string `json:"note"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "invalid request"})
		return
	}
	ref := strings.TrimSpace(req.CredentialRef)
	// Validate the reference shape always; the enabled switch only decides
	// whether L0b becomes active. A saved-but-disabled reference is allowed.
	ok, reason := bailianv2.ValidateBailianV2CredentialRef(ref)
	if !ok {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": reason})
		return
	}
	source := model.BailianBillingSource{
		SourceID:      "bailian-l0b-primary",
		ChannelID:     req.ChannelID,
		CredentialRef: ref,
		Enabled:       req.Enabled,
		Status:        "CONFIGURED",
		LastCheckedAt: time.Now().Unix(),
		Note:          strings.TrimSpace(req.Note),
		UpdatedAt:     time.Now().Unix(),
	}
	if err := model.DB.Save(&source).Error; err != nil {
		common.SysError("bailian v2 billing source save failed: " + err.Error())
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "save failed"})
		return
	}
	enabled, statusReason := bailianV2BillingSourceStatus(model.DB)
	c.JSON(http.StatusOK, gin.H{
		"success":     true,
		"l0b_enabled": enabled,
		"l0b_reason":  statusReason,
	})
}

// SetBailianV2Override stores one explicit L4 override. Mode is ABSOLUTE
// (a fixed amount) or MULTIPLIER (times the mirrored amount). Value must be
// a positive decimal string; NaN/Inf/non-numeric/negative are rejected.
func SetBailianV2Override(c *gin.Context) {
	if model.DB == nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "database unavailable"})
		return
	}
	var req struct {
		EntryID  string `json:"entry_id"`
		Mode     string `json:"mode"`
		Value    string `json:"value"`
		Currency string `json:"currency"`
		Note     string `json:"note"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "invalid request"})
		return
	}
	entryID := strings.TrimSpace(req.EntryID)
	if entryID == "" || len(entryID) > 64 {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "entry_id is required"})
		return
	}
	mode := strings.ToUpper(strings.TrimSpace(req.Mode))
	if mode != "ABSOLUTE" && mode != "MULTIPLIER" {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "mode must be ABSOLUTE or MULTIPLIER"})
		return
	}
	amount, err := decimal.NewFromString(strings.TrimSpace(req.Value))
	if err != nil || amount.IsNegative() || amount.IsZero() {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "value must be a positive decimal"})
		return
	}
	override := model.BailianUterPriceOverride{
		OverrideID: "l4-" + entryID,
		EntryID:    entryID,
		Mode:       mode,
		Value:      amount.String(),
		Currency:   strings.ToUpper(strings.TrimSpace(req.Currency)),
		Note:       strings.TrimSpace(req.Note),
		UpdatedAt:  time.Now().Unix(),
		UpdatedBy:  "operator",
	}
	if err := model.DB.Save(&override).Error; err != nil {
		common.SysError("bailian v2 override save failed: " + err.Error())
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "save failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "entry_id": entryID, "mode": mode, "value": override.Value})
}

// DeleteBailianV2Override removes one explicit L4 override. It never touches
// the mirror price rows; absence is a no-op success (idempotent).
func DeleteBailianV2Override(c *gin.Context) {
	if model.DB == nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "database unavailable"})
		return
	}
	entryID := strings.TrimSpace(c.Param("entry_id"))
	if entryID == "" {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "entry_id is required"})
		return
	}
	if err := model.DB.Where("entry_id = ?", entryID).Delete(&model.BailianUterPriceOverride{}).Error; err != nil {
		common.SysError("bailian v2 override delete failed: " + err.Error())
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "delete failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "entry_id": entryID})
}

// GetUterRouteMirrorMode returns the opt-in state of a Uter-Router channel.
// It is a read-only status helper for the operator configuration UI.
func GetUterRouteMirrorMode(c *gin.Context) {
	channelID, err := strconv.Atoi(strings.TrimSpace(c.Query("channel_id")))
	if err != nil || channelID <= 0 {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "valid channel_id is required"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success":     true,
		"channel_id":  channelID,
		"mirror_mode": service.UterRouteMirrorModeEnabled(channelID),
	})
}

// SetUterRouteMirrorMode is the operator-only write entrance for the pure
// mirror opt-in (design Uter-Router §11.2 D1/D2/D3). AI callers must never
// enable it automatically; the UI requires an explicit operator action.
func SetUterRouteMirrorMode(c *gin.Context) {
	var req struct {
		ChannelID int  `json:"channel_id"`
		Enabled   bool `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "invalid request"})
		return
	}
	if req.ChannelID <= 0 {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "valid channel_id is required"})
		return
	}
	channel, err := model.GetChannelById(req.ChannelID, true)
	if err != nil || channel == nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "channel not found"})
		return
	}
	if channel.Type != constant.ChannelTypeUterRoute {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "channel is not Uter-Router"})
		return
	}
	if err := service.SetUterRouteMirrorMode(req.ChannelID, req.Enabled); err != nil {
		common.SysError("uterroute mirror mode save failed: " + err.Error())
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "save failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success":     true,
		"channel_id":  req.ChannelID,
		"mirror_mode": service.UterRouteMirrorModeEnabled(req.ChannelID),
	})
}

// GetUterMirrorMode is the brand-neutral read entrance for the pure mirror
// mode of any self-built upstream brand channel (Uter-Router / Uter-Claude /
// Uter-GPT). It shares the Uter-Router option and default-on semantics so a
// single channel can never hold two divergent flags.
func GetUterMirrorMode(c *gin.Context) {
	channelID, err := strconv.Atoi(strings.TrimSpace(c.Query("channel_id")))
	if err != nil || channelID <= 0 {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "valid channel_id is required"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success":     true,
		"channel_id":  channelID,
		"mirror_mode": service.UterMirrorModeEnabled(channelID),
	})
}

// SetUterMirrorMode is the operator-only write entrance for the pure mirror
// mode across the three self-built upstream brand channels. AI callers must
// never enable it automatically; the UI requires an explicit operator action.
func SetUterMirrorMode(c *gin.Context) {
	var req struct {
		ChannelID int  `json:"channel_id"`
		Enabled   bool `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "invalid request"})
		return
	}
	if req.ChannelID <= 0 {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "valid channel_id is required"})
		return
	}
	channel, err := model.GetChannelById(req.ChannelID, true)
	if err != nil || channel == nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "channel not found"})
		return
	}
	if !service.IsUterMirrorBrandChannelType(channel.Type) {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "channel is not an Uter upstream brand channel"})
		return
	}
	if err := service.SetUterMirrorMode(req.ChannelID, req.Enabled); err != nil {
		common.SysError("uter mirror mode save failed: " + err.Error())
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "save failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success":     true,
		"channel_id":  req.ChannelID,
		"mirror_mode": service.UterMirrorModeEnabled(req.ChannelID),
	})
}
