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
package operation_setting

import "testing"

func TestDefaultUterRouteCreditPurchaseCostRate(t *testing.T) {
	if DefaultUterRouteCreditPurchaseCostRate != 6.886 {
		t.Fatalf("Uter Route default credit purchase cost rate = %v, want 6.886", DefaultUterRouteCreditPurchaseCostRate)
	}
}

func TestUterRouteCreditPurchaseCostRateRoundTrip(t *testing.T) {
	previous := GetUterRouteCreditPurchaseCostRate()
	t.Cleanup(func() { SetUterRouteCreditPurchaseCostRate(previous) })

	SetUterRouteCreditPurchaseCostRate(7.5)
	if got := GetUterRouteCreditPurchaseCostRate(); got != 7.5 {
		t.Fatalf("Uter Route credit purchase cost rate = %v, want 7.5", got)
	}
}

func TestUterClaudeAndGPTCreditPurchaseCostRateDefaults(t *testing.T) {
	if DefaultUterClaudeCreditPurchaseCostRate != 1.0304 {
		t.Fatalf("Uter-Claude default credit purchase cost rate = %v, want 1.0304", DefaultUterClaudeCreditPurchaseCostRate)
	}
	if DefaultUterGPTCreditPurchaseCostRate != 1.0304 {
		t.Fatalf("Uter-GPT default credit purchase cost rate = %v, want 1.0304", DefaultUterGPTCreditPurchaseCostRate)
	}
	if DefaultUterBailianCreditPurchaseCostRate != 1.0 {
		t.Fatalf("Uter-Bailian default credit purchase cost rate = %v, want 1.0", DefaultUterBailianCreditPurchaseCostRate)
	}
}

func TestUterBailianCreditPurchaseCostRateIsIsolated(t *testing.T) {
	previousBailian := GetUterBailianCreditPurchaseCostRate()
	previousAPI := GetUterAPICreditPurchaseCostRate()
	previousGPT := GetUterGPTCreditPurchaseCostRate()
	t.Cleanup(func() {
		SetUterBailianCreditPurchaseCostRate(previousBailian)
		SetUterAPICreditPurchaseCostRate(previousAPI)
		SetUterGPTCreditPurchaseCostRate(previousGPT)
	})

	SetUterAPICreditPurchaseCostRate(1.0304)
	SetUterGPTCreditPurchaseCostRate(3.5)
	SetUterBailianCreditPurchaseCostRate(1.25)
	if got := GetUterBailianCreditPurchaseCostRate(); got != 1.25 {
		t.Fatalf("Uter-Bailian credit purchase cost rate = %v, want 1.25", got)
	}
	if got := GetUterAPICreditPurchaseCostRate(); got != 1.0304 {
		t.Fatalf("Uter-API rate was changed by Uter-Bailian: %v", got)
	}
	if got := GetUterGPTCreditPurchaseCostRate(); got != 3.5 {
		t.Fatalf("Uter-GPT rate was changed by Uter-Bailian: %v", got)
	}
}

func TestUterClaudeAndGPTCreditPurchaseCostRateRoundTrip(t *testing.T) {
	previousClaude := GetUterClaudeCreditPurchaseCostRate()
	previousGPT := GetUterGPTCreditPurchaseCostRate()
	t.Cleanup(func() {
		SetUterClaudeCreditPurchaseCostRate(previousClaude)
		SetUterGPTCreditPurchaseCostRate(previousGPT)
	})

	SetUterClaudeCreditPurchaseCostRate(2.5)
	SetUterGPTCreditPurchaseCostRate(3.5)
	if got := GetUterClaudeCreditPurchaseCostRate(); got != 2.5 {
		t.Fatalf("Uter-Claude credit purchase cost rate = %v, want 2.5", got)
	}
	if got := GetUterGPTCreditPurchaseCostRate(); got != 3.5 {
		t.Fatalf("Uter-GPT credit purchase cost rate = %v, want 3.5", got)
	}
}

func TestGetCreditPurchaseCostRateForProvider(t *testing.T) {
	previousAPI := GetUterAPICreditPurchaseCostRate()
	previousRoute := GetUterRouteCreditPurchaseCostRate()
	previousClaude := GetUterClaudeCreditPurchaseCostRate()
	previousGPT := GetUterGPTCreditPurchaseCostRate()
	previousBailian := GetUterBailianCreditPurchaseCostRate()
	t.Cleanup(func() {
		SetUterAPICreditPurchaseCostRate(previousAPI)
		SetUterRouteCreditPurchaseCostRate(previousRoute)
		SetUterClaudeCreditPurchaseCostRate(previousClaude)
		SetUterGPTCreditPurchaseCostRate(previousGPT)
		SetUterBailianCreditPurchaseCostRate(previousBailian)
	})

	SetUterAPICreditPurchaseCostRate(1.0304)
	SetUterRouteCreditPurchaseCostRate(6.886)
	SetUterClaudeCreditPurchaseCostRate(2.5)
	SetUterGPTCreditPurchaseCostRate(3.5)
	SetUterBailianCreditPurchaseCostRate(1.0)

	cases := []struct {
		name     string
		provider string
		want     float64
	}{
		{"Uter Route uses select rate", "uterroute", 6.886},
		{"Uter-Claude uses its own rate", "uterclaude", 2.5},
		{"Uter-GPT uses its own rate", "utergpt", 3.5},
		{"Uter-Bailian uses its own rate", "uterbailian", 1.0},
		{"Uter.api uses subscription rate", "uterapi", 1.0304},
		{"generic provider uses subscription rate", "newapi", 1.0304},
		{"empty provider uses subscription rate", "", 1.0304},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := GetCreditPurchaseCostRateForProvider(tc.provider); got != tc.want {
				t.Fatalf("GetCreditPurchaseCostRateForProvider(%q) = %v, want %v", tc.provider, got, tc.want)
			}
		})
	}
}

func TestDefaultCreditPurchaseCostRateForProvider(t *testing.T) {
	cases := []struct {
		provider string
		want     float64
	}{
		{"uterroute", 6.886},
		{"uterclaude", 1.0304},
		{"utergpt", 1.0304},
		{"uterbailian", 1.0},
		{"uterapi", 1.0304},
		{"newapi", 1.0304},
	}
	for _, tc := range cases {
		if got := DefaultCreditPurchaseCostRateForProvider(tc.provider); got != tc.want {
			t.Fatalf("DefaultCreditPurchaseCostRateForProvider(%q) = %v, want %v", tc.provider, got, tc.want)
		}
	}
}
