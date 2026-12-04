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
)

// TestSoftenedInflationMatrix pins the evidence gate that lets a high ratio be
// treated as a heuristic limitation instead of a false usage report. The first
// case is the real 2026-12-03 sonnet-5-5 probe: 142 reported vs 55 estimated.
func TestSoftenedInflationMatrix(t *testing.T) {
	cases := []struct {
		name         string
		ratio        float64
		completion   int
		probeMax     int
		reconMatched bool
		expect       bool
	}{
		{
			name:         "real sonnet-5-5 with verified charge",
			ratio:        2.58,
			completion:   142,
			probeMax:     256,
			reconMatched: true,
			expect:       true,
		},
		{
			name:         "same ratio without verified charge",
			ratio:        2.58,
			completion:   142,
			probeMax:     256,
			reconMatched: false,
			expect:       false,
		},
		{
			name:         "ratio at 2.5 boundary",
			ratio:        2.5,
			completion:   142,
			probeMax:     256,
			reconMatched: true,
			expect:       false,
		},
		{
			name:         "just above 2.5 boundary",
			ratio:        2.51,
			completion:   142,
			probeMax:     256,
			reconMatched: true,
			expect:       true,
		},
		{
			name:         "report exceeds hard gate budget",
			ratio:        2.58,
			completion:   513,
			probeMax:     256,
			reconMatched: true,
			expect:       false,
		},
		{
			name:         "report exactly at hard gate budget",
			ratio:        2.58,
			completion:   512,
			probeMax:     256,
			reconMatched: true,
			expect:       true,
		},
		{
			name:         "no reported completion",
			ratio:        2.58,
			completion:   0,
			probeMax:     256,
			reconMatched: true,
			expect:       false,
		},
		{
			name:         "missing budget",
			ratio:        2.58,
			completion:   142,
			probeMax:     0,
			reconMatched: true,
			expect:       false,
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expect, softenedInflation(tc.ratio, tc.completion, tc.probeMax, tc.reconMatched))
		})
	}
}
