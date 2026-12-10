package controller

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"github.com/uter-ai/uter/model"
	"gorm.io/gorm"
)

// TestBailianV2MatrixReadsEntriesOfLatestSnapshot pins two regressions at
// once:
//  1. entries are joined to their spec by spec_id — joining spec IDs against
//     entry_id returned zero rows and rendered every card empty even though a
//     published snapshot existed;
//  2. only the latest published snapshot is projected, so history from an
//     earlier version never shows up as a current price.
func TestBailianV2MatrixReadsEntriesOfLatestSnapshot(t *testing.T) {
	previousDB := model.DB
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, model.EnsureBailianV2Tables(db))
	model.DB = db
	t.Cleanup(func() { model.DB = previousDB })

	require.NoError(t, db.Create(&model.BailianSnapshot{
		SnapshotID: "snap-old", SourceURL: "https://example.test/pricing",
		Version: "1", Published: true, FetchedAt: 100,
	}).Error)
	require.NoError(t, db.Create(&model.BailianSnapshot{
		SnapshotID: "snap-new", SourceURL: "https://example.test/pricing",
		Version: "2", Published: true, FetchedAt: 200,
	}).Error)

	// Same content-derived IDs in both snapshots, different amounts.
	for _, c := range []struct{ snapshot, amount string }{
		{"snap-old", "2"}, {"snap-new", "3"},
	} {
		require.NoError(t, db.Create(&model.BailianPriceSpec{
			SnapshotID: c.snapshot, SpecID: "spec-1", ModelID: "qwen3.7-plus",
			Region: "cn-beijing", DeploymentScope: "cn",
		}).Error)
		require.NoError(t, db.Create(&model.BailianPriceEntry{
			SnapshotID: c.snapshot, EntryID: "entry-1", SpecID: "spec-1", DimensionKey: "key-1",
			PathRegion: "cn-beijing", PathScope: "cn",
			PathMode: "not_applicable", PathTier: "not_applicable",
			PathModality: "not_applicable", PathOutputMod: "not_applicable",
			PathOutputSpec: "not_applicable", PathTranslation: "not_applicable",
			PathChargeType: "not_applicable", PathAssetType: "not_applicable",
			PathWindow: "not_applicable", PathCall: "none",
			PathCache: "not_applicable", PathPromptExt: "not_applicable",
			BillingUnit: "TOKEN_PER_MILLION", CellState: model.BailianCellVerified,
		}).Error)
		require.NoError(t, db.Create(&model.BailianPriceComponent{
			SnapshotID: c.snapshot, ComponentID: "comp-1", EntryID: "entry-1",
			ItemKey: "input", Amount: c.amount, Currency: "CNY", Unit: "元/百万Token",
		}).Error)
	}

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/bailian/v2/matrix", nil)
	GetBailianV2Matrix(c)

	var body struct {
		Success    bool   `json:"success"`
		Message    string `json:"message"`
		SnapshotID string `json:"snapshot_id"`
		Rows       []struct {
			Cells []struct {
				Amount string `json:"amount"`
			} `json:"cells"`
		} `json:"rows"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body), w.Body.String())
	require.True(t, body.Success, body.Message)
	require.Equal(t, "snap-new", body.SnapshotID)
	require.Len(t, body.Rows, 1, "only the latest published snapshot must be projected")
	require.Len(t, body.Rows[0].Cells, 1)
	require.Equal(t, "3", body.Rows[0].Cells[0].Amount, "the newest amount must win")
}
