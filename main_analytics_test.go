package main

import (
	"os"
	"strings"
	"testing"
)

// TestInjectUmamiAnalyticsIsNonBlocking locks the root cause of slow page
// opens: analytics injected with `defer` in <head> blocks DOMContentLoaded
// until the (slow, external) script downloads, holding back first paint of
// every page. Analytics must stay off the critical path with `async`, the same
// mechanism gtag.js uses.
func TestInjectUmamiAnalyticsIsNonBlocking(t *testing.T) {
	oldIndex := indexPage
	oldID, hadID := os.LookupEnv("UMAMI_WEBSITE_ID")
	oldURL, hadURL := os.LookupEnv("UMAMI_SCRIPT_URL")
	t.Cleanup(func() {
		indexPage = oldIndex
		if hadID {
			os.Setenv("UMAMI_WEBSITE_ID", oldID)
		} else {
			os.Unsetenv("UMAMI_WEBSITE_ID")
		}
		if hadURL {
			os.Setenv("UMAMI_SCRIPT_URL", oldURL)
		} else {
			os.Unsetenv("UMAMI_SCRIPT_URL")
		}
	})

	indexPage = []byte("head<!--umami-->\ntail")
	os.Setenv("UMAMI_WEBSITE_ID", "test-site-id")
	os.Unsetenv("UMAMI_SCRIPT_URL")

	InjectUmamiAnalytics()
	got := string(indexPage)

	if !strings.Contains(got, "<script async src=\"https://analytics.umami.is/script.js\"") {
		t.Fatalf("umami script must be injected with async and default URL, got: %s", got)
	}
	if strings.Contains(got, "defer") {
		t.Fatalf("umami script must NOT use defer (it blocks DOMContentLoaded), got: %s", got)
	}
	if !strings.Contains(got, "data-website-id=\"test-site-id\"") {
		t.Fatalf("umami website id missing, got: %s", got)
	}
}
