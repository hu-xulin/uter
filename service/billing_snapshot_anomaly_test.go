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
package service

import (
	"errors"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/model"
	relaycommon "github.com/uter-ai/uter/relay/common"
)

func setupBillingSnapshotAnomalyDB(t *testing.T) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(
		&model.BillingPriceSnapshot{},
		&model.BillingSnapshotAnomaly{},
	))
	previous := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previous })
}

func TestMarkBillingSnapshotErrorPersistsQueryableAccountingAnomaly(t *testing.T) {
	setupBillingSnapshotAnomalyDB(t)

	info := &relaycommon.RelayInfo{RequestId: "req-anomaly-1", OriginModelName: "gpt-a"}
	markBillingSnapshotError(nil, info, errors.New("database unavailable"))

	rows, err := model.ListBillingSnapshotAnomalies(20)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, model.BillingSnapshotAnomalyWriteFailed, rows[0].Reason)
	require.Equal(t, "req-anomaly-1", rows[0].RequestId)
	require.Equal(t, "gpt-a", rows[0].ModelName)
	require.Contains(t, rows[0].Detail, "database unavailable")
}

func TestSaveBillingPriceSnapshotForChargeRejectsIncompleteContract(t *testing.T) {
	setupBillingSnapshotAnomalyDB(t)

	require.Error(t, model.SaveBillingPriceSnapshotForCharge(model.BillingPriceSnapshot{
		ModelName: "gpt-a", PriceContract: `{"mode":"ratio"}`,
	}), "a charge snapshot without a request ID is not an auditable contract")

	require.Error(t, model.SaveBillingPriceSnapshotForCharge(model.BillingPriceSnapshot{
		RequestId: "req-2", PriceContract: `{"mode":"ratio"}`,
	}), "a charge snapshot without a model name is not an auditable contract")

	require.Error(t, model.SaveBillingPriceSnapshotForCharge(model.BillingPriceSnapshot{
		RequestId: "req-3", ModelName: "gpt-a",
	}), "a charge snapshot without a price contract is not an auditable contract")

	require.NoError(t, model.SaveBillingPriceSnapshotForCharge(model.BillingPriceSnapshot{
		RequestId: "req-4", ModelName: "gpt-a", PriceContract: `{"mode":"ratio"}`,
	}))
}

func TestMissingTaskSettlementSnapshotIsMarkedLegacyNotFabricated(t *testing.T) {
	setupBillingSnapshotAnomalyDB(t)

	task := &model.Task{TaskID: "task-legacy-1"}
	task.Properties.OriginModelName = "video-a"
	task.PrivateData.Execution = &model.TaskExecutionSnapshot{RequestID: "req-legacy-1"}

	updateTaskPriceSnapshotSettlement(task, 5000, 4000, `{"seconds":5}`, model.BillingSnapshotStatusSettled)

	rows, err := model.ListBillingSnapshotAnomalies(20)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, model.BillingSnapshotAnomalyLegacyMissing, rows[0].Reason)
	require.Equal(t, "task-legacy-1", rows[0].TaskId)
	require.Equal(t, "req-legacy-1", rows[0].RequestId)

	_, err = model.GetBillingPriceSnapshot("req-legacy-1", "task-legacy-1", "video-a")
	require.ErrorIs(t, err, gorm.ErrRecordNotFound, "legacy marker must never fabricate a price contract")
}
