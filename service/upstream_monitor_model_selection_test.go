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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Round-two defect #3 / case M13: the monitor must report on EVERY model the
// operator selected. The old selectProbeModels collapsed image/video models by
// vendor/version, so selecting "all models" silently dropped variants and
// produced no independent detection or billing result for them. Cost control
// belongs in per-model budgets and the concurrency semaphore, never in
// discarding user-selected models.
func TestSelectProbeModelsKeepsEverySelectedModel(t *testing.T) {
	selected := []string{
		"qwen-max",                    // text
		"wan2.7-image-pro",            // same vendor/version family
		"wan2.7-image",                // must NOT be dropped
		"wan2.7-image-pro-2026-03-03", // must NOT be dropped
		"seedance-1.0",                // video family
		"seedance-1.0-pro",            // must NOT be dropped
	}
	require.Equal(t, selected, selectProbeModels(selected),
		"every user-selected model must get an independent probe and report")
}

// Exact duplicates (the same model name submitted twice) may be collapsed —
// that is not a distinct model. But distinct names, even of the same modality,
// must all survive.
func TestSelectProbeModelsOnlyDropsExactDuplicates(t *testing.T) {
	models := []string{
		"", "  ",
		"gpt-5.6-luna",
		"qwen-image-2.0",
		"qwen-image-2.0-pro",
		"qwen-image-2.0", // exact duplicate of an earlier entry
	}
	assert.Equal(t,
		[]string{"gpt-5.6-luna", "qwen-image-2.0", "qwen-image-2.0-pro"},
		selectProbeModels(models),
		"distinct image variants must survive; only exact duplicates and blanks are removed")
}
