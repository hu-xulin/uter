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

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/uter-ai/uter/bailianv2"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// GetBailianV2Matrix returns the published V2 mirror projection as a card
// matrix. It reads only the latest published snapshot; historical rows are
// never returned as current prices.
func GetBailianV2Matrix(c *gin.Context) {
	if model.DB == nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "database unavailable"})
		return
	}
	modelID := c.Query("model")
	region := c.Query("region")

	var snapshot model.BailianSnapshot
	if err := model.DB.Where("published = ?", true).Order("fetched_at DESC").First(&snapshot).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "no published mirror snapshot"})
		return
	}
	specs, err := bailianv2.LoadPublishedSpecs(model.DB, modelID, region)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": err.Error()})
		return
	}
	var entries []model.BailianPriceEntry
	if err := model.DB.Where("entry_id IN (?)", specIDs(specs)).Find(&entries).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": err.Error()})
		return
	}
	entryIDs := make([]string, 0, len(entries))
	for _, e := range entries {
		entryIDs = append(entryIDs, e.EntryID)
	}
	var components []model.BailianPriceComponent
	if err := model.DB.Where("entry_id IN (?)", entryIDs).Find(&components).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": err.Error()})
		return
	}
	matrix := bailianv2.ProjectDisplayMatrix(specs, entries, components)
	c.JSON(http.StatusOK, gin.H{
		"success":     true,
		"snapshot_id": snapshot.SnapshotID,
		"fetched_at":  snapshot.FetchedAt,
		"rows":        matrix.Rows,
	})
}

func specIDs(specs []model.BailianPriceSpec) []string {
	ids := make([]string, 0, len(specs))
	for _, s := range specs {
		ids = append(ids, s.SpecID)
	}
	return ids
}

// SyncBailianV2Mirror runs one collect->parse->publish cycle on demand. It is
// operator-triggered and uses the same pipeline as the scheduler (no manual
// per-price approval; unknown structures are isolated, not published).
func SyncBailianV2Mirror(c *gin.Context) {
	if model.DB == nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "database unavailable"})
		return
	}
	pub := &bailianv2.BailianV2Publisher{DB: model.DB}
	scheduler := &bailianv2.BailianV2Scheduler{
		Publisher: pub,
		Config:    bailianv2.BailianV2ScheduleConfig{Enabled: true, IntervalSec: 60},
	}
	result, err := scheduler.SyncOnce(c.Request.Context())
	if err != nil {
		common.SysError("bailian v2 mirror sync failed: " + err.Error())
		c.JSON(http.StatusOK, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"status":  result.Status,
		"reason":  result.Reason,
	})
}
