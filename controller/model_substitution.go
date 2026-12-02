/*
Copyright (C) 2023-2026 Uter.ai

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

For commercial licensing, please contact support@uter.ai
*/
package controller

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/service"
)

// GetChannelModelSubstitutions returns the upstream model substitutions proven
// by this channel's real gateway charges. It is read-only and derived from
// immutable response_model observations, so it never triggers a probe or
// spends tokens. Both the channel wizard and the monitor picker consume it to
// mark models whose upstream actually served a different model.
func GetChannelModelSubstitutions(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "invalid channel id"})
		return
	}
	substitutions := model.ListChannelModelSubstitutions(id, 500)
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"channel_id":    id,
			"substitutions": substitutions,
		},
	})
}

type modelSubstitutionProbeRequest struct {
	// ChannelID is set for saved channels: the server reads the real key from
	// storage and ignores any browser-supplied key/base URL.
	ChannelID int    `json:"channel_id"`
	KeyIndex  int    `json:"key_index"`
	BaseURL   string `json:"base_url"`
	Key       string `json:"key"`
	Protocol  string `json:"protocol"`
	// ChannelType is used for unsaved drafts to derive the wire protocol.
	ChannelType  int      `json:"channel_type"`
	ModelMapping string   `json:"model_mapping"`
	Models       []string `json:"models"`
}

// ProbeChannelModelSubstitutions performs an operator-initiated identity
// probe for the models shown in the channel wizard. It is deliberately NOT
// automatic: each model is one tiny paid upstream call. The response is a
// report only; nothing is written to channel configuration or pricing.
// POST /api/channel/model_substitutions/probe
func ProbeChannelModelSubstitutions(c *gin.Context) {
	var req modelSubstitutionProbeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	models := make([]string, 0, len(req.Models))
	seen := map[string]struct{}{}
	for _, name := range req.Models {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if _, exists := seen[name]; exists {
			continue
		}
		seen[name] = struct{}{}
		models = append(models, name)
	}
	if len(models) == 0 || len(models) > service.MaxModelSubstitutionProbeModels() {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}

	baseURL := strings.TrimSpace(req.BaseURL)
	apiKey := strings.TrimSpace(req.Key)
	protocol := strings.TrimSpace(req.Protocol)
	mapping := service.ParseModelMapping(req.ModelMapping)
	if req.ChannelID <= 0 && apiKey == "" {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	if req.ChannelID > 0 {
		endpoint, err := service.ChannelEndpoint(req.ChannelID, req.KeyIndex)
		if err != nil {
			common.ApiError(c, err)
			return
		}
		baseURL = endpoint.BaseURL
		apiKey = endpoint.APIKey
		mapping = endpoint.ModelMapping
		channel, err := model.GetChannelById(req.ChannelID, false)
		if err != nil || channel == nil {
			common.ApiErrorT(c, "Channel not found")
			return
		}
		// A saved channel's protocol is authoritative; a browser-supplied
		// value is ignored so a wrong form value cannot send OpenAI JSON to an
		// Anthropic endpoint.
		protocol = service.UpstreamProtocolForChannel(channel.Type)
	} else if protocol == "" {
		protocol = service.UpstreamProtocolForChannel(req.ChannelType)
	}
	if protocol != service.UpstreamProtocolOpenAI && protocol != service.UpstreamProtocolAnthropic {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	if err := service.ValidateProbeBaseURL(baseURL); err != nil {
		common.ApiError(c, err)
		return
	}

	results := service.ProbeModelSubstitutions(
		c.Request.Context(), baseURL, apiKey, protocol, mapping, models,
	)
	substitutions := make([]model.ModelSubstitution, 0)
	for _, row := range results {
		if !row.Substituted {
			continue
		}
		substitutions = append(substitutions, model.ModelSubstitution{
			ChannelID:      req.ChannelID,
			RequestedModel: row.RequestedModel,
			ReturnedModel:  row.ReturnedModel,
		})
	}
	common.ApiSuccess(c, gin.H{
		"checked":       len(results),
		"substitutions": substitutions,
		"results":       results,
	})
}
