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
	"regexp"
	"sort"
	"strings"
)

// Probe cost ceilings (USD) for a single model in a single monitor run.
// Monitoring is an opt-in, low-cost health check, never a benchmark: each
// probe must stay inside these caps so an unattended or repeated run cannot
// turn into a billing event. Text is chat-token metered; image/video task
// models are per-call metered and are additionally de-duplicated by
// vendor/version before probing.
const (
	probeCostCapTextUSD  = 0.001
	probeCostCapImageUSD = 0.01
	probeCostCapVideoUSD = 0.1
)

// probeModality classifies a model into the billing class that decides its
// cost ceiling. Classification is name-based and deliberately conservative:
// video/audio markers win over image, and a task-model marker wins over a
// plain chat model. Unknown models are treated as text (the cheapest cap).
type probeModality int

const (
	probeModalityText probeModality = iota
	probeModalityImage
	probeModalityVideo
)

var (
	probeVideoMarkers = []string{"video", "seedance", "kling", "sora", "wan2", "wan3"}
	probeImageMarkers = []string{"image", "dall-e", "flux", "stable-diffusion", "z-image"}
	probeAudioMarkers = []string{"tts", "speech", "music", "audio", "asr"}
)

func classifyProbeModality(model string) probeModality {
	lower := strings.ToLower(strings.TrimSpace(model))
	for _, marker := range probeVideoMarkers {
		if strings.Contains(lower, marker) {
			return probeModalityVideo
		}
	}
	for _, marker := range probeAudioMarkers {
		if strings.Contains(lower, marker) {
			// Audio task calls are per-call like images; use the image cap.
			return probeModalityImage
		}
	}
	for _, marker := range probeImageMarkers {
		if strings.Contains(lower, marker) {
			return probeModalityImage
		}
	}
	return probeModalityText
}

func probeCostCapUSD(modality probeModality) float64 {
	switch modality {
	case probeModalityVideo:
		return probeCostCapVideoUSD
	case probeModalityImage:
		return probeCostCapImageUSD
	default:
		return probeCostCapTextUSD
	}
}

// versionTokenRE extracts a coarse vendor/version key from a model name so
// "wan2.7-image-pro" and "wan2.7-image" collapse to one probe. It keeps the
// leading vendor token and the first dotted/numeric version marker.
var versionTokenRE = regexp.MustCompile(`([a-z]+[0-9]+(?:[._-][0-9]+)*)`)

// probeDedupeKey returns the group key used to avoid paying twice for the same
// vendor/version of an image or video model. Text models are never collapsed.
// The key keeps modality + vendor/version prefix, discarding capability
// suffixes such as "-pro", "-flash", "-2026-03-03".
func probeDedupeKey(model string) string {
	modality := classifyProbeModality(model)
	if modality == probeModalityText {
		return ""
	}
	lower := strings.ToLower(strings.TrimSpace(model))
	match := versionTokenRE.FindString(lower)
	prefix := match
	if prefix == "" {
		// No numeric version: use the first two hyphen-separated words, which
		// separates "gpt-image" from "flux-image" without paying for each size.
		parts := strings.FieldsFunc(lower, func(r rune) bool {
			return r == '-' || r == '_' || r == '.' || r == ' '
		})
		if len(parts) >= 2 {
			prefix = parts[0] + "-" + parts[1]
		} else if len(parts) == 1 {
			prefix = parts[0]
		}
	}
	return string(rune('0'+int(modality))) + ":" + prefix
}

// selectProbeModels applies the cost policy to a task's model list:
//   - text models are kept (their per-call budget is capped in the probe code);
//   - image/video models are de-duplicated by vendor/version, keeping the
//     lexically first name so the selection is deterministic.
//
// The original model order is otherwise preserved so report identity and
// existing behaviour stay stable.
func selectProbeModels(models []string) []string {
	seen := make(map[string]struct{})
	result := make([]string, 0, len(models))
	for _, model := range models {
		model = strings.TrimSpace(model)
		if model == "" {
			continue
		}
		key := probeDedupeKey(model)
		if key != "" {
			if _, exists := seen[key]; exists {
				continue
			}
			seen[key] = struct{}{}
		}
		result = append(result, model)
	}
	return result
}

// sortedProbeModels returns a stable copy for deterministic test assertions.
func sortedProbeModels(models []string) []string {
	out := append([]string(nil), models...)
	sort.Strings(out)
	return out
}
