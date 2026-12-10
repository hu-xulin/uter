package model

import (
	"fmt"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"gorm.io/gorm"
)

// legacyUterChannelTypeRemaps moves the five Uter-owned branded channels out of
// the 64-68 range. Those numbers were easy to confuse with channel IDs shown
// in the admin Channels page, so the dedicated wizard channels now live in a
// reserved 1001-1005 block. Existing rows must follow the constants or all
// pricing/routing dispatch would silently stop recognizing them.
var legacyUterChannelTypeRemaps = []struct {
	from int
	to   int
	name string
}{
	{from: 64, to: constant.ChannelTypeUterAPI, name: "Uter-API"},
	{from: 65, to: constant.ChannelTypeUterRoute, name: "Uter-Router"},
	{from: 66, to: constant.ChannelTypeUterClaude, name: "Uter-Claude"},
	{from: 67, to: constant.ChannelTypeUterGPT, name: "Uter-GPT"},
	{from: 68, to: constant.ChannelTypeUterBailian, name: "Uter-Bailian"},
}

// MigrateUterCustomChannelTypes remaps legacy branded channel rows on startup.
// It is idempotent: after the first run no row matches the legacy numbers, so
// later startups perform no writes. Channel IDs, groups and credentials are
// untouched; only the type discriminator changes.
func MigrateUterCustomChannelTypes(db *gorm.DB) (int64, error) {
	if db == nil || !db.Migrator().HasTable(&Channel{}) {
		return 0, nil
	}

	var migrated int64
	for _, remap := range legacyUterChannelTypeRemaps {
		if remap.from == remap.to {
			continue
		}
		result := db.Model(&Channel{}).
			Where("type = ?", remap.from).
			Update("type", remap.to)
		if result.Error != nil {
			return migrated, fmt.Errorf("remap legacy %s channel type %d to %d: %w",
				remap.name, remap.from, remap.to, result.Error)
		}
		migrated += result.RowsAffected
	}
	if migrated > 0 {
		common.SysLog(fmt.Sprintf("remapped %d legacy Uter branded channel rows to the 1001-1005 type block", migrated))
	}
	return migrated, nil
}
