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
package model

import (
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// The Models / Model Settings pages and the Channels pages keep separate
// prefill group tables. This guards that boundary: a group created on one side
// must never appear in the other side's list, and the legacy migration must be
// idempotent.
func TestModelPrefillGroupsStayIsolatedFromSharedTable(t *testing.T) {
	previous := DB
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	DB = db
	t.Cleanup(func() { DB = previous })

	if err := DB.AutoMigrate(&PrefillGroup{}, &ModelPrefillGroup{}); err != nil {
		t.Fatalf("migrate prefill tables: %v", err)
	}

	legacy := &PrefillGroup{Name: "legacy-model", Type: "model", Items: JSONValue([]byte(`["gpt-4o"]`))}
	if err := legacy.Insert(); err != nil {
		t.Fatalf("insert legacy group: %v", err)
	}
	channelSide := &PrefillGroup{Name: "channel-only", Type: "tag", Items: JSONValue([]byte(`["x"]`))}
	if err := channelSide.Insert(); err != nil {
		t.Fatalf("insert channel group: %v", err)
	}

	if err := MigrateModelPrefillGroups(); err != nil {
		t.Fatalf("migrate model prefill groups: %v", err)
	}
	migrated, err := GetAllModelPrefillGroups("model")
	if err != nil {
		t.Fatalf("list model groups: %v", err)
	}
	if len(migrated) != 1 || migrated[0].Name != "legacy-model" {
		t.Fatalf("expected the legacy model group to migrate, got %+v", migrated)
	}

	// Creating on the model side must not leak into the shared table.
	modelsOnly := &ModelPrefillGroup{Name: "models-only", Type: "model", Items: JSONValue([]byte(`["claude"]`))}
	if err := modelsOnly.Insert(); err != nil {
		t.Fatalf("insert model group: %v", err)
	}
	shared, err := GetAllPrefillGroups("")
	if err != nil {
		t.Fatalf("list shared groups: %v", err)
	}
	for _, group := range shared {
		if group.Name == "models-only" {
			t.Fatalf("model-side group leaked into the shared table: %+v", shared)
		}
	}

	// The reverse direction: shared rows never appear on the model side.
	for _, group := range migrated {
		if group.Name == "channel-only" {
			t.Fatalf("shared row leaked into the model table: %+v", migrated)
		}
	}

	// Re-running the migration must not duplicate rows.
	if err := MigrateModelPrefillGroups(); err != nil {
		t.Fatalf("second migrate: %v", err)
	}
	again, err := GetAllModelPrefillGroups("model")
	if err != nil {
		t.Fatalf("list model groups again: %v", err)
	}
	if len(again) != 2 {
		t.Fatalf("migration is not idempotent, got %d rows", len(again))
	}
}
