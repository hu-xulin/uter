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
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/uter-ai/uter/model"
)

func TestPriceUpdateOverviewCountsFromDatabase(t *testing.T) {
	withPriceUpdateRunDB(t, func() {
		runs := []model.PriceUpdateRun{
			{RunID: "overview-1", ChannelID: 30, Status: model.RunAwaitingApproval, CreatedAt: 100},
			{RunID: "overview-2", ChannelID: 30, Status: model.RunFailed, CreatedAt: 200},
			{RunID: "overview-3", ChannelID: 31, Status: model.RunCompleted, CreatedAt: 300},
			{RunID: "overview-4", ChannelID: 31, Status: model.RunInvalidated, CreatedAt: 150},
		}
		for _, run := range runs {
			require.NoError(t, model.CreatePriceUpdateRun(model.DB, run))
		}
		overview, err := GetPriceUpdateOverview(50)
		require.NoError(t, err)
		require.Equal(t, 1, overview.AwaitingApproval)
		require.Equal(t, 1, overview.FailedRuns)
		require.Equal(t, 1, overview.CompletedRuns)
		require.Equal(t, 1, overview.InvalidatedRuns)
		require.Equal(t, int64(300), overview.LastRunAt)
		require.Len(t, overview.RecentRuns, 4)
		require.Equal(t, 1, overview.StatusCounts[string(model.RunAwaitingApproval)])
		require.Equal(t, 1, overview.StatusCounts[string(model.RunFailed)])
		require.Equal(t, 1, overview.StatusCounts[string(model.RunCompleted)])
		require.Equal(t, 1, overview.StatusCounts[string(model.RunInvalidated)])
	})
}

func TestListPriceUpdateRunsByChannel(t *testing.T) {
	withPriceUpdateRunDB(t, func() {
		for _, run := range []model.PriceUpdateRun{
			{RunID: "list-1", ChannelID: 40, Status: model.RunCompleted},
			{RunID: "list-2", ChannelID: 41, Status: model.RunRunning},
			{RunID: "list-3", ChannelID: 40, Status: model.RunFailed},
		} {
			require.NoError(t, model.CreatePriceUpdateRun(model.DB, run))
		}
		runs, err := ListPriceUpdateRuns(40)
		require.NoError(t, err)
		require.Len(t, runs, 2)
		require.Equal(t, "list-3", runs[0].RunID) // newest first
		other, err := ListPriceUpdateRuns(99)
		require.NoError(t, err)
		require.Empty(t, other)
	})
}
