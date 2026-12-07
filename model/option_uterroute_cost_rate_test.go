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
	"strconv"
	"testing"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/setting/operation_setting"
)

func TestUterRouteCreditPurchaseCostRateOption(t *testing.T) {
	key := "UterRouteCreditPurchaseCostRate"

	// Valid positive finite values must be accepted.
	for _, value := range []string{"6.886", "7.5", "0.01"} {
		if err := validateOptionValue(key, value); err != nil {
			t.Fatalf("validateOptionValue(%s, %q) error: %v", key, value, err)
		}
	}
	// Empty, zero, negative and non-finite values must be rejected.
	for _, value := range []string{"", " ", "0", "-1", "abc", "NaN", "Inf", "1e309", "6,886"} {
		if err := validateOptionValue(key, value); err == nil {
			t.Fatalf("%q should be rejected for %s, got nil", value, key)
		}
	}

	previous := operation_setting.GetUterRouteCreditPurchaseCostRate()
	t.Cleanup(func() { operation_setting.SetUterRouteCreditPurchaseCostRate(previous) })
	if err := updateOptionMap(key, "7.5"); err != nil {
		t.Fatalf("updateOptionMap(%s) error: %v", key, err)
	}
	if got := operation_setting.GetUterRouteCreditPurchaseCostRate(); got != 7.5 {
		t.Fatalf("Uter Route cost rate = %v, want 7.5", got)
	}
	// Invalid values fail closed without error and fall back to the default.
	if err := updateOptionMap(key, "not-a-number"); err != nil {
		t.Fatalf("updateOptionMap(%s) should fail closed without error: %v", key, err)
	}
	if got := operation_setting.GetUterRouteCreditPurchaseCostRate(); got != operation_setting.DefaultUterRouteCreditPurchaseCostRate {
		t.Fatalf("invalid Uter Route cost rate = %v, want default %v", got, operation_setting.DefaultUterRouteCreditPurchaseCostRate)
	}
}

func TestUterRouteCreditPurchaseCostRateOptionDefault(t *testing.T) {
	if got := common.OptionMap["UterRouteCreditPurchaseCostRate"]; got == "" {
		t.Fatal("UterRouteCreditPurchaseCostRate must be present in default OptionMap")
	}
}

func TestUterBailianCreditPurchaseCostRateOptionDefault(t *testing.T) {
	if got := common.OptionMap["UterBailianCreditPurchaseCostRate"]; got == "" {
		t.Fatal("UterBailianCreditPurchaseCostRate must be present in default OptionMap")
	}
}

func TestUterClaudeAndGPTCreditPurchaseCostRateOptions(t *testing.T) {
	cases := []struct {
		key         string
		get         func() float64
		set         func(float64)
		defaultRate float64
		customRate  float64
	}{
		{
			key:         "UterClaudeCreditPurchaseCostRate",
			get:         operation_setting.GetUterClaudeCreditPurchaseCostRate,
			set:         operation_setting.SetUterClaudeCreditPurchaseCostRate,
			defaultRate: operation_setting.DefaultUterClaudeCreditPurchaseCostRate,
			customRate:  2.5,
		},
		{
			key:         "UterGPTCreditPurchaseCostRate",
			get:         operation_setting.GetUterGPTCreditPurchaseCostRate,
			set:         operation_setting.SetUterGPTCreditPurchaseCostRate,
			defaultRate: operation_setting.DefaultUterGPTCreditPurchaseCostRate,
			customRate:  3.5,
		},
		{
			key:         "UterBailianCreditPurchaseCostRate",
			get:         operation_setting.GetUterBailianCreditPurchaseCostRate,
			set:         operation_setting.SetUterBailianCreditPurchaseCostRate,
			defaultRate: operation_setting.DefaultUterBailianCreditPurchaseCostRate,
			customRate:  1.25,
		},
	}

	for _, tc := range cases {
		t.Run(tc.key, func(t *testing.T) {
			for _, value := range []string{"1.0304", "2.5", "0.01"} {
				if err := validateOptionValue(tc.key, value); err != nil {
					t.Fatalf("validateOptionValue(%s, %q) error: %v", tc.key, value, err)
				}
			}
			for _, value := range []string{"", " ", "0", "-1", "abc", "NaN", "Inf", "1e309", "1,0304"} {
				if err := validateOptionValue(tc.key, value); err == nil {
					t.Fatalf("%q should be rejected for %s, got nil", value, tc.key)
				}
			}

			previous := tc.get()
			t.Cleanup(func() { tc.set(previous) })
			if err := updateOptionMap(tc.key, strconv.FormatFloat(tc.customRate, 'f', -1, 64)); err != nil {
				t.Fatalf("updateOptionMap(%s) error: %v", tc.key, err)
			}
			if got := tc.get(); got != tc.customRate {
				t.Fatalf("%s = %v, want %v", tc.key, got, tc.customRate)
			}

			if err := updateOptionMap(tc.key, "not-a-number"); err != nil {
				t.Fatalf("updateOptionMap(%s) should fail closed without error: %v", tc.key, err)
			}
			if got := tc.get(); got != tc.defaultRate {
				t.Fatalf("invalid %s = %v, want default %v", tc.key, got, tc.defaultRate)
			}
			if got := common.OptionMap[tc.key]; got == "" {
				t.Fatalf("%s must be present in default OptionMap", tc.key)
			}
		})
	}
}
