package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// ErrUpstreamSyncLockUnavailable means NO usable cross-instance lock backend
// is present (Redis is down AND the durable DB lock table is missing). Provider
// syncs MUST fail closed in that state: a process-local mutex cannot guard
// another gateway instance, and continuing unlocked would let two instances
// race on the same read-modify-write price history.
var ErrUpstreamSyncLockUnavailable = errors.New("upstream sync lock backend unavailable")

// upstreamSyncLockTTL bounds how long a crashed instance can block scheduled
// syncs. A normal run takes seconds and releases the lock explicitly; 30
// minutes meant one killed process silently stopped price auto-updates for
// half an hour, so the fallback expiry is kept short. Upserts are idempotent,
// which makes the rare overlap after an overrun harmless.
const upstreamSyncLockTTL = 5 * time.Minute
const upstreamSyncDBLockTTL = 10 * time.Minute

const releaseUpstreamSyncLockScript = `
if redis.call("GET", KEYS[1]) == ARGV[1] then
	return redis.call("DEL", KEYS[1])
end
return 0
`

// AcquireUterRouteUpstreamSyncLock is the single cross-instance guard used by
// both the scheduled Uter Route task and the manual sync endpoint. The manual
// path previously relied on a process-local mutex only, so two instances could
// race on the read-modify-write audit history and lose change records.
func AcquireUterRouteUpstreamSyncLock(ctx context.Context) (func(), bool, error) {
	return acquireUpstreamSyncLock(ctx, "uterroute-upstream")
}

// acquireUpstreamSyncLock prevents duplicate provider syncs across instances.
// It uses Redis when Redis is configured, otherwise the durable
// system_task_locks table. A Redis command error is fail-closed rather than
// falling back: the command may have acquired the Redis lease despite a lost
// response, and switching to DB could admit a second writer. A process-local
// mutex is never accepted as a cross-instance substitute.
func acquireUpstreamSyncLock(ctx context.Context, name string) (func(), bool, error) {
	if common.RedisEnabled && common.RDB != nil {
		raw := make([]byte, 16)
		if _, err := rand.Read(raw); err != nil {
			return nil, false, fmt.Errorf("generate sync lock token: %w", err)
		}
		token := hex.EncodeToString(raw)
		key := "uter:sync-lock:" + name
		acquired, err := common.RDB.SetNX(ctx, key, token, upstreamSyncLockTTL).Result()
		if err != nil {
			return nil, false, fmt.Errorf("acquire sync lock: %w", err)
		}
		if !acquired {
			return nil, false, nil
		}
		release := func() {
			_ = common.RDB.Eval(context.Background(), releaseUpstreamSyncLockScript, []string{key}, token).Err()
		}
		return release, true, nil
	}
	return acquireUpstreamSyncDBLock(name)
}

// acquireUpstreamSyncDBLock is the Redis-unavailable fallback. It reuses the
// owner-tagged, lease-bounded SystemTaskLock used by channel pricing syncs, so
// a delayed or crashed task cannot hold the lock forever and release verifies
// the owner. A stale lease (locked_until in the past) can be reclaimed.
func acquireUpstreamSyncDBLock(name string) (func(), bool, error) {
	if model.DB == nil || !model.DB.Migrator().HasTable(&model.SystemTaskLock{}) {
		return nil, false, ErrUpstreamSyncLockUnavailable
	}
	owner, err := common.GenerateRandomCharsKey(16)
	if err != nil {
		return nil, false, fmt.Errorf("generate sync lock owner: %w", err)
	}
	lockName := "upstream-sync:" + name
	acquired, err := model.TryAcquireSystemTaskLock(
		lockName, lockName, owner,
		time.Now().Add(upstreamSyncDBLockTTL).Unix(),
	)
	if err != nil {
		return nil, false, fmt.Errorf("acquire DB sync lock: %w", err)
	}
	if !acquired {
		return nil, false, nil
	}
	release := func() {
		if err := model.ReleaseSystemTaskLock(lockName, owner); err != nil {
			common.SysError(common.LogText("release upstream sync lock failed: name=%s error=%v", name, err))
		}
	}
	return release, true, nil
}
