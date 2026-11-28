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

import "testing"

func TestNormalizeUpstreamMonitorRequestDefaultsToManual(t *testing.T) {
	req := upstreamMonitorTaskRequest{
		Name:                "manual-by-default",
		BaseURL:             "https://example.invalid/v1",
		Protocol:            "openai",
		CheckIntervalMinute: 30,
		Models:              []string{"gpt-test"},
	}

	if err := normalizeUpstreamMonitorRequest(&req); err != nil {
		t.Fatalf("normalize request: %v", err)
	}
	if req.Enabled == nil {
		t.Fatal("enabled must be normalized to an explicit value")
	}
	if *req.Enabled {
		t.Fatal("omitted enabled must create a manual task")
	}
}

func TestNormalizeUpstreamMonitorRequestKeepsExplicitEnable(t *testing.T) {
	enabled := true
	req := upstreamMonitorTaskRequest{
		Name:                "explicitly-enabled",
		BaseURL:             "https://example.invalid/v1",
		Protocol:            "openai",
		CheckIntervalMinute: 30,
		Models:              []string{"gpt-test"},
		Enabled:             &enabled,
	}

	if err := normalizeUpstreamMonitorRequest(&req); err != nil {
		t.Fatalf("normalize request: %v", err)
	}
	if req.Enabled == nil || !*req.Enabled {
		t.Fatal("explicit enabled=true must be preserved")
	}
}
