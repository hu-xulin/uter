package service

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/pkg/billingexpr"
)

// Regression: Bailian publishes two per-second price matrices for i2v/r2v
// video models — with audio and without audio. The help-center page encodes
// that distinction in the row qualifier (`无声视频` / `audio=false`), which is
// also appended to range_name. `bailianPageVideoPriceType` used to read only
// the resolution and emitted `video_ratio_720p` for both matrices, so the
// `*_no_audio` price key never existed and `bailianVideoTaskExpression` could
// never build its `u("audio") ? with : without` branch. The generated sale
// expression charged every request the audio rate regardless of the audio
// flag — 13 Bailian video models were affected (9 configured, 4 needs_review).
//
// The audio-aware branch itself was already present and tested; the break was
// in the page→type normalization. Lock both the type mapping and the resulting
// expression here.
func TestBailianPageVideoPriceTypeEncodesSilentMatrix(t *testing.T) {
	require.Equal(t, "video_ratio_720p", bailianPageVideoPriceType("720P"))
	require.Equal(t, "video_ratio_720p_no_audio", bailianPageVideoPriceType("无声视频 720P"))
	require.Equal(t, "video_ratio_1080p_no_audio", bailianPageVideoPriceType("audio=false 1080P"))
	require.Equal(t, "video_ratio_1080p_no_audio", bailianPageVideoPriceType("无声视频\naudio=false|1080P"))
	// The with-audio matrix must stay on the plain resolution key.
	require.Equal(t, "video_ratio_720p", bailianPageVideoPriceType("有声视频 720P"))
	require.Equal(t, "video_ratio_720p", bailianPageVideoPriceType("audio=true 720P"))
}

// parseBailianVideoPriceKey must round-trip the silent type into the noAudio
// key so the expression builder can pair it with the audio rate.
func TestParseBailianVideoPriceKeySilentMatrix(t *testing.T) {
	key, ok := parseBailianVideoPriceKey("video_ratio_720p_no_audio")
	require.True(t, ok)
	require.Equal(t, "720P", key.resolution)
	require.True(t, key.noAudio)

	withAudio, ok := parseBailianVideoPriceKey("video_ratio_720p")
	require.True(t, ok)
	require.False(t, withAudio.noAudio)
}

// End-to-end on the real wan2.6-i2v-flash matrix: the page-normalized types
// (video_ratio_<res> for audio, video_ratio_<res>_no_audio for silent) must
// drive an executable expression that branches on u("audio") with the correct
// with/without prices for each resolution.
func TestBailianVideoTaskExpressionAudioAwareFromPageTypes(t *testing.T) {
	components := []model.ChannelPricingComponent{
		{Type: "video_ratio_720p", Unit: "per_second", USD: model.MoneyFromFloat(0.3)},
		{Type: "video_ratio_1080p", Unit: "per_second", USD: model.MoneyFromFloat(0.5)},
		{Type: "video_ratio_720p_no_audio", Unit: "per_second", USD: model.MoneyFromFloat(0.15)},
		{Type: "video_ratio_1080p_no_audio", Unit: "per_second", USD: model.MoneyFromFloat(0.25)},
	}
	expr := bailianVideoTaskExpression(components)
	require.NotEmpty(t, expr)
	require.Contains(t, expr, `u("audio") ? 0.5 : 0.25`)
	require.Contains(t, expr, `u("audio") ? 0.3 : 0.15`)

	// When the upstream page publishes only one matrix (11 of the 13 models),
	// there is no audio/silent distinction to encode: the single published
	// rate is used as before. The fix must not fabricate a missing silent row
	// nor change these models' existing price.
	partial := []model.ChannelPricingComponent{
		{Type: "video_ratio_720p", Unit: "per_second", USD: model.MoneyFromFloat(0.3)},
	}
	require.Equal(t,
		`tier("bailian-video", u("seconds") * (0.3))`,
		bailianVideoTaskExpression(partial),
		"single-matrix models keep their existing expression")
}

// wan2.6-i2v-flash real matrix × 0.8 batch rule (channel 1403, id 9217).
// The stored sale expression currently ignores audio and charges the silent
// rate for every request. This locks the corrected expression that the data
// migration must write, and proves it compiles and evaluates both audio modes.
func TestWan26I2VFlashCorrectedSaleExpression(t *testing.T) {
	const expr = `tier("bailian-video", u("seconds") * (u("resolution") == "720P" ? (u("audio") ? 0.0359281437 : 0.0179640719) : (u("audio") ? 0.0598802395 : 0.0299401198)))`
	_, err := billingexpr.CompileFromCache(expr)
	require.NoError(t, err)

	price := func(resolution string, audio bool) float64 {
		usage := map[string]any{"seconds": 1.0, "resolution": resolution, "audio": audio}
		result, _, evalErr := billingexpr.RunExprWithRequest(expr, billingexpr.TokenParams{}, billingexpr.RequestInput{Usage: usage})
		require.NoError(t, evalErr)
		return result
	}
	// Audio/silent differ by 2x; resolutions differ by ~1.67x.
	require.InDelta(t, 0.0359281437, price("720P", true), 1e-9)
	require.InDelta(t, 0.0179640719, price("720P", false), 1e-9)
	require.InDelta(t, 0.0598802395, price("1080P", true), 1e-9)
	require.InDelta(t, 0.0299401198, price("1080P", false), 1e-9)
}
