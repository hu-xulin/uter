package model

import (
	"errors"
	"fmt"
	"sync"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ChannelSettingIDCounter is the single-row, durable allocator for channel
// settings ids. The previous allocator derived the next id from MAX(id) on the
// settings table itself, so deleting the highest-numbered channel made the
// number available again: after UD2000/UD2001/UD2002, removing UD2002 made the
// next creation reuse UD2002. A settings id is the bare key of every shared
// per-channel row (pricing, sync state, upstream invoice), so a reused number
// can inherit the deleted channel's configuration.
//
// The counter only ever moves forward. Deleting a settings row never lowers it,
// which makes allocation monotonic within an installation.
type ChannelSettingIDCounter struct {
	ID     int `gorm:"primaryKey"`
	LastID int `gorm:"column:last_id;not null"`
}

func (ChannelSettingIDCounter) TableName() string {
	return "channel_setting_id_counter"
}

const (
	channelSettingIDCounterRowID = 1
	channelSettingIDCASRetries   = 8
)

var channelSettingIDMutex sync.Mutex

// ensureChannelSettingIDCounter installs the counter row if it is missing and
// raises it to at least the largest id already present. Raising is required for
// upgrades: existing databases have settings rows but no counter yet, and
// manually inserted rows may sit above anything the allocator previously
// handed out. It is idempotent and safe for concurrent startup.
func ensureChannelSettingIDCounter(db *gorm.DB) error {
	if db == nil {
		return errors.New("database is not initialized")
	}
	if !db.Migrator().HasTable(&ChannelSettingIDCounter{}) {
		if err := db.AutoMigrate(&ChannelSettingIDCounter{}); err != nil {
			return fmt.Errorf("create channel settings id counter table: %w", err)
		}
	}

	var maxID int
	if db.Migrator().HasTable(&ChannelSetting{}) {
		if err := db.Model(&ChannelSetting{}).
			Select("COALESCE(MAX(id), 0)").Scan(&maxID).Error; err != nil {
			return fmt.Errorf("read largest channel settings id: %w", err)
		}
	}

	// ChannelSettingIDBase is the first usable id, so the counter starts one
	// below it: the first allocation is 2000, displayed as "UD 2000".
	floor := ChannelSettingIDBase - 1
	if maxID > floor {
		floor = maxID
	}

	seed := ChannelSettingIDCounter{
		ID:     channelSettingIDCounterRowID,
		LastID: floor,
	}
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&seed).Error; err != nil {
		return fmt.Errorf("initialize channel settings id counter: %w", err)
	}
	if err := db.Model(&ChannelSettingIDCounter{}).
		Where("id = ? AND last_id < ?", channelSettingIDCounterRowID, floor).
		UpdateColumn("last_id", floor).Error; err != nil {
		return fmt.Errorf("raise channel settings id counter: %w", err)
	}
	return nil
}

// nextChannelSettingID reserves the next id from the durable counter.
//
// The process mutex serialises this process's read-compare-write; the CAS
// UPDATE keeps it correct across instances. A failed CAS is retried against the
// freshly written value instead of reusing a number another instance claimed.
func nextChannelSettingID() (int, error) {
	channelSettingIDMutex.Lock()
	defer channelSettingIDMutex.Unlock()

	if DB == nil {
		return 0, errors.New("database is not initialized")
	}
	if err := ensureChannelSettingIDCounter(DB); err != nil {
		return 0, err
	}

	for attempt := 0; attempt < channelSettingIDCASRetries; attempt++ {
		var counter ChannelSettingIDCounter
		if err := DB.First(&counter, channelSettingIDCounterRowID).Error; err != nil {
			return 0, fmt.Errorf("read channel settings id counter: %w", err)
		}
		next := counter.LastID + 1
		result := DB.Model(&ChannelSettingIDCounter{}).
			Where("id = ? AND last_id = ?", channelSettingIDCounterRowID, counter.LastID).
			UpdateColumn("last_id", next)
		if result.Error != nil {
			return 0, fmt.Errorf("advance channel settings id counter: %w", result.Error)
		}
		if result.RowsAffected == 1 {
			return next, nil
		}
	}
	return 0, errors.New("channel settings id counter was contended too many times")
}
