// Command rejudge-bailian-crosscheck repairs the narrow set of Bailian price
// rows that the old official-list/billing-expression cross-check wrongly
// marked as needs_review. It defaults to a read-only preview; pass -apply only
// after the caller has backed up the target database and authorized the write.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/glebarez/sqlite"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
	"github.com/uter-ai/uter/service"
	"gorm.io/gorm"
)

func main() {
	dbPath := flag.String("db", "one-api.db", "SQLite database path")
	channelID := flag.Int("channel", 1273, "channel id to remediate")
	apply := flag.Bool("apply", false, "write the remediation instead of previewing it")
	flag.Parse()

	if *channelID <= 0 {
		fmt.Fprintln(os.Stderr, "channel id must be positive")
		os.Exit(2)
	}
	if _, err := os.Stat(*dbPath); err != nil {
		fmt.Fprintf(os.Stderr, "database %q is not accessible: %v\n", *dbPath, err)
		os.Exit(2)
	}

	common.SetMainDatabaseType(common.DatabaseTypeSQLite)
	common.SetLogDatabaseType(common.DatabaseTypeSQLite)
	common.SQLitePath = common.SQLiteForeignKeysEnabledDSN(*dbPath)
	db, err := gorm.Open(sqlite.Open(common.SQLitePath), &gorm.Config{})
	if err != nil {
		fmt.Fprintf(os.Stderr, "open database failed: %v\n", err)
		os.Exit(1)
	}
	model.DB = db

	result, err := service.RejudgeBailianOfficialListCrossCheck(*channelID, *apply)
	if err != nil {
		fmt.Fprintf(os.Stderr, "rejudge failed: %v\n", err)
		os.Exit(1)
	}
	encoded, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "encode result failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(string(encoded))
}
