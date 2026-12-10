package service

import (
	"testing"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestFinishAppliedSyncTasksMarksAppliedTopicsSucceeded locks the root cause of
// unbounded system_tasks growth: finishAppliedSyncTasks was defined but never
// invoked, so node-sync tasks (sync_<topic>) stayed pending forever. The master
// runner must call it; this test verifies that when the online node reports it
// applied the newest revision, all older pending tasks of that topic are marked
// succeeded in one pass, and that the operation is idempotent.
func TestFinishAppliedSyncTasksMarksAppliedTopicsSucceeded(t *testing.T) {
	truncate(t)
	// system_instances is not part of truncate(); migrate and isolate it explicitly.
	require.NoError(t, model.DB.AutoMigrate(&model.SystemInstance{}))
	require.NoError(t, model.DB.Exec("DELETE FROM system_instances").Error)
	t.Cleanup(func() { model.DB.Exec("DELETE FROM system_instances") })

	const topic = "options"
	taskType := model.SyncTaskType(topic)
	now := common.GetTimestamp()

	// Seed several pending sync tasks, as periodic topic writes would.
	var newestID int64
	seededIDs := make([]string, 0, 5)
	for i := 0; i < 5; i++ {
		taskID, err := model.GenerateSystemTaskID()
		require.NoError(t, err)
		task := &model.SystemTask{
			TaskID:  taskID,
			Type:    taskType,
			Status:  model.SystemTaskStatusPending,
			Payload: `{"node":"test"}`,
		}
		require.NoError(t, model.DB.Create(task).Error)
		newestID = task.ID
		seededIDs = append(seededIDs, taskID)
	}

	countSeededByStatus := func(status model.SystemTaskStatus) int64 {
		t.Helper()
		var n int64
		require.NoError(t, model.DB.Model(&model.SystemTask{}).
			Where("task_id IN ? AND status = ?", seededIDs, status).Count(&n).Error)
		return n
	}

	// One online node that reports it already applied the newest revision.
	info := map[string]any{
		"sync": map[string]any{
			topic: NodeSyncTopicState{Revision: newestID, AppliedAt: now},
		},
	}
	require.NoError(t, model.UpsertSystemInstance("test-node", info, now-60, now))

	pendingBefore, err := model.PendingSyncTaskTypes()
	require.NoError(t, err)
	assert.Contains(t, pendingBefore, taskType)

	finishAppliedSyncTasks()

	assert.Zero(t, countSeededByStatus(model.SystemTaskStatusPending), "applied sync tasks must no longer be pending")
	assert.EqualValues(t, 5, countSeededByStatus(model.SystemTaskStatusSucceeded), "all seeded tasks must be marked succeeded")

	// Idempotency: a second pass leaves the terminal rows untouched.
	finishAppliedSyncTasks()
	assert.EqualValues(t, 5, countSeededByStatus(model.SystemTaskStatusSucceeded))
}
