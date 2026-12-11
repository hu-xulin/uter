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
	"encoding/base64"
	"strings"
	"testing"
)

func TestPricingSnapshotCodecRoundTrip(t *testing.T) {
	// A realistic snapshot: repeated price-row shape compresses well.
	plain := `{"fingerprint":"abc","models":["m1","m2"],"records":` +
		`[{"model_name":"m1","channel_original_price":1.5,"uter_sale_price":2.0},` +
		`{"model_name":"m2","channel_original_price":1.5,"uter_sale_price":2.0}]}`

	stored := EncodePricingSnapshot(plain)
	if !strings.HasPrefix(stored, pricingSnapshotPrefix) {
		t.Fatalf("expected compressed marker, got %q", stored[:min(len(stored), 16)])
	}
	if len(stored) >= len(plain) {
		t.Fatalf("compression must reduce size: stored=%d plain=%d", len(stored), len(plain))
	}
	got, err := DecodePricingSnapshot(stored)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got != plain {
		t.Fatalf("round trip mismatch:\n want %s\n got  %s", plain, got)
	}
}

func TestPricingSnapshotLegacyPlaintextPassthrough(t *testing.T) {
	// Historical rows begin with '{' or '[' and carry no compression marker.
	for _, legacy := range []string{
		`{"models":["gpt-6-luna"],"records":[{"model_name":"gpt-6-luna"}]}`,
		`[]`,
		`{"records":[]}`,
	} {
		got, err := DecodePricingSnapshot(legacy)
		if err != nil {
			t.Fatalf("legacy %q decode: %v", legacy, err)
		}
		if got != legacy {
			t.Fatalf("legacy %q must pass through verbatim, got %q", legacy, got)
		}
		if encoded := EncodePricingSnapshot(legacy); encoded != legacy {
			t.Fatalf("short legacy %q should not be compressed, got %q", legacy, encoded)
		}
	}
}

func TestPricingSnapshotEncodeIdempotent(t *testing.T) {
	plain := strings.Repeat(`{"model_name":"m","price":1.25},`, 40)
	once := EncodePricingSnapshot(plain)
	twice := EncodePricingSnapshot(once)
	if twice != once {
		t.Fatal("encoding an already-encoded snapshot must be idempotent")
	}
	got, err := DecodePricingSnapshot(twice)
	if err != nil || got != plain {
		t.Fatalf("double-encoded decode mismatch: err=%v equal=%v", err, got == plain)
	}
}

func TestPricingSnapshotDecodeCorruptFailsClosed(t *testing.T) {
	cases := map[string]string{
		"bad base64":     pricingSnapshotPrefix + "!!!not-base64!!!",
		"bad gzip":       pricingSnapshotPrefix + base64.StdEncoding.EncodeToString([]byte("not gzip")),
		"truncated gzip": pricingSnapshotPrefix + base64.StdEncoding.EncodeToString([]byte{0x1f, 0x8b, 0x08}),
	}
	for name, stored := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := DecodePricingSnapshot(stored)
			if err == nil {
				t.Fatalf("corrupt snapshot must fail closed, got %q", got)
			}
			if !strings.Contains(err.Error(), "corrupt compressed pricing snapshot") {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestPricingSnapshotEmptyPassthrough(t *testing.T) {
	if got := EncodePricingSnapshot(""); got != "" {
		t.Fatalf("empty encode must stay empty, got %q", got)
	}
	got, err := DecodePricingSnapshot("")
	if err != nil || got != "" {
		t.Fatalf("empty decode must stay empty: got=%q err=%v", got, err)
	}
}
