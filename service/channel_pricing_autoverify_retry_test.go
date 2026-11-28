/*
Copyright (C) 2023-2026 Uter.ai

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT WARRANTY OF ANY KIND, either expressed or implied, including
but not limited to the warranties of merchantability, fitness for a
particular purpose and noninfringement. In no event shall the authors or
copyright holders be liable for any claim, damages or other liability,
whether in an action of contract, tort or otherwise, arising from, out of
or in connection with the software or the use or other dealings in the
software.

For commercial licensing, please contact support@uter.ai
*/
package service

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/common"
)

// flakyUterAPICatalogServer fails the first failTimes /api/pricing requests,
// then serves the stable catalogue. It lets us prove the catalog parity fetch
// is retried instead of giving up after one transient upstream error.
func flakyUterAPICatalogServer(t *testing.T, failTimes int64) (*httptest.Server, *atomic.Int64) {
	t.Helper()
	var pricingCalls atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/pricing":
			if pricingCalls.Add(1) <= failTimes {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"error":"transient"}`))
				return
			}
			_, _ = w.Write([]byte(uterAPIFixPricing))
		case "/v1/models":
			_, _ = w.Write([]byte(`{"data":[{"id":"model-a"}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return server, &pricingCalls
}

// TestAutoVerifyCatalogRetriesTransientUpstreamFailure proves that a transient
// /api/pricing error during catalog parity is retried, and that the eventual
// successful snapshot is persisted as a completeness report.
func TestAutoVerifyCatalogRetriesTransientUpstreamFailure(t *testing.T) {
	db := setupUterAPIFixDB(t)
	server, pricingCalls := flakyUterAPICatalogServer(t, 2)
	channel := newUterAPIFixChannel(db, server.URL, "model-a", "Group A")

	autoVerifyChannelCatalogWithContext(context.Background(), channel.Id)

	require.GreaterOrEqual(t, pricingCalls.Load(), int64(3),
		"catalog parity must retry a transient pricing fetch at least twice")
	key := ChannelPricingCatalogVerifyPrefix + strconv.Itoa(channel.Id)
	raw := common.GetOption(key)
	require.NotEmpty(t, raw, "a successful retry must persist the catalog verify report")
	assert.Contains(t, raw, `"catalog_compared":true`)
}

// TestAutoVerifyCatalogRecordsEventAfterRetryExhaustion proves that a
// persistent catalog fetch failure emits one bounded observability event
// instead of failing silently.
func TestAutoVerifyCatalogRecordsEventAfterRetryExhaustion(t *testing.T) {
	db := setupUterAPIFixDB(t)
	server, pricingCalls := flakyUterAPICatalogServer(t, 100)
	channel := newUterAPIFixChannel(db, server.URL, "model-a", "Group A")

	autoVerifyChannelCatalogWithContext(context.Background(), channel.Id)

	require.GreaterOrEqual(t, pricingCalls.Load(), int64(channelPricingCatalogVerifyMaxAttempts),
		"a persistent failure must consume every configured attempt")
	raw := common.GetOption(UterAPIObservabilityEventsOption)
	require.NotEmpty(t, raw, "a persistent catalog failure must emit an observability event")
	assert.True(t, strings.Contains(raw, UterAPIEventCatalogVerifyFailed),
		fmt.Sprintf("expected event %s in %s", UterAPIEventCatalogVerifyFailed, raw))
	key := ChannelPricingCatalogVerifyPrefix + strconv.Itoa(channel.Id)
	assert.Empty(t, common.GetOption(key), "no completeness claim may be persisted when the catalog was never fetched")
}
