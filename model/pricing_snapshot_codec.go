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
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"errors"
	"io"
	"strings"
)

// pricingSnapshotPrefix marks a gzip+base64 encoded PricingRelease.ModelSnapshot.
// It is deliberately not valid JSON, so it can never collide with the legacy
// plaintext snapshots (which always begin with '{' or '['). Any stored value
// without this prefix is treated as legacy plaintext and returned verbatim.
const pricingSnapshotPrefix = "UTFZ1:"

var errCorruptPricingSnapshot = errors.New("corrupt compressed pricing snapshot")

// EncodePricingSnapshot compresses a plaintext JSON snapshot for storage.
//
// It returns the original string unchanged when compression fails or does not
// reduce size, so the ledger can never be made unreadable by this optimization.
// The encoding is self-describing via pricingSnapshotPrefix, so readers can
// handle both old plaintext rows and new compressed rows without a data migration.
func EncodePricingSnapshot(plain string) string {
	if plain == "" || strings.HasPrefix(plain, pricingSnapshotPrefix) {
		return plain
	}
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write([]byte(plain)); err != nil {
		return plain
	}
	if err := zw.Close(); err != nil {
		return plain
	}
	encoded := pricingSnapshotPrefix + base64.StdEncoding.EncodeToString(buf.Bytes())
	if len(encoded) >= len(plain) {
		return plain
	}
	return encoded
}

// DecodePricingSnapshot restores a plaintext JSON snapshot from storage.
//
// Legacy plaintext is returned verbatim; compressed values are base64-decoded
// and gunzipped. A malformed compressed value fails closed with an error rather
// than being passed to callers as if it were valid JSON.
func DecodePricingSnapshot(stored string) (string, error) {
	if !strings.HasPrefix(stored, pricingSnapshotPrefix) {
		return stored, nil
	}
	payload := strings.TrimPrefix(stored, pricingSnapshotPrefix)
	raw, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		return "", errCorruptPricingSnapshot
	}
	zr, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return "", errCorruptPricingSnapshot
	}
	defer zr.Close()
	out, err := io.ReadAll(zr)
	if err != nil {
		return "", errCorruptPricingSnapshot
	}
	return string(out), nil
}
