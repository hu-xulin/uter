package model

import (
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/uter-ai/uter/constant"
)

func TestMigrateUterCustomChannelTypes(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&Channel{}))

	channels := []Channel{
		{Name: "api", Type: 64},
		{Name: "route", Type: 65},
		{Name: "claude", Type: 66},
		{Name: "gpt", Type: 67},
		{Name: "bailian", Type: 68},
		{Name: "openai", Type: constant.ChannelTypeOpenAI},
	}
	for i := range channels {
		require.NoError(t, db.Create(&channels[i]).Error)
	}

	migrated, err := MigrateUterCustomChannelTypes(db)
	require.NoError(t, err)
	assert.EqualValues(t, 5, migrated)

	got := make(map[string]int)
	var rows []struct {
		Name string
		Type int
	}
	require.NoError(t, db.Model(&Channel{}).Select("name, type").Find(&rows).Error)
	for _, row := range rows {
		got[row.Name] = row.Type
	}
	assert.Equal(t, map[string]int{
		"api":     constant.ChannelTypeUterAPI,
		"route":   constant.ChannelTypeUterRoute,
		"claude":  constant.ChannelTypeUterClaude,
		"gpt":     constant.ChannelTypeUterGPT,
		"bailian": constant.ChannelTypeUterBailian,
		"openai":  constant.ChannelTypeOpenAI,
	}, got)

	// Re-running must be a no-op; the new type numbers are already current.
	migrated, err = MigrateUterCustomChannelTypes(db)
	require.NoError(t, err)
	assert.Zero(t, migrated)
}
