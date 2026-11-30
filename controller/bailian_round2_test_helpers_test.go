package controller

import (
	"testing"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/service"
)

// allowLocalBailianControllerFixture authorises an httptest loopback endpoint
// as a self-hosted Bailian-compatible upstream. This is the explicit opt-in
// the production guard requires; test assertions stay unchanged.
func allowLocalBailianControllerFixture(t *testing.T) {
	t.Helper()
	previous := common.OptionMap
	common.OptionMap = map[string]string{service.BailianAllowPrivateEndpoints: "true"}
	t.Cleanup(func() { common.OptionMap = previous })
}
