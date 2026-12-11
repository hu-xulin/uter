package model

import (
	"fmt"
	"log"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/uter-ai/uter/common"

	"github.com/uter-ai/uter/constant"

	"github.com/glebarez/sqlite"
	"gorm.io/driver/clickhouse"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var commonGroupCol string
var commonKeyCol string
var commonTrueVal string
var commonFalseVal string

var logKeyCol string
var logGroupCol string

// jsonScanBytes 归一化 json 列的驱动返回值:不同驱动/协议模式下同一列可能
// 以 []byte 或 string 返回,静默丢弃 string 会导致字段被清零而不报错。
func jsonScanBytes(value any) []byte {
	switch v := value.(type) {
	case []byte:
		return v
	case string:
		return []byte(v)
	default:
		return nil
	}
}

func initCol() {
	// init common column names
	if common.UsingMainDatabase(common.DatabaseTypePostgreSQL) {
		commonGroupCol = `"group"`
		commonKeyCol = `"key"`
		commonTrueVal = "true"
		commonFalseVal = "false"
	} else {
		commonGroupCol = "`group`"
		commonKeyCol = "`key`"
		commonTrueVal = "1"
		commonFalseVal = "0"
	}
	switch common.LogDatabaseType() {
	case common.DatabaseTypePostgreSQL:
		logGroupCol = `"group"`
		logKeyCol = `"key"`
	default:
		logGroupCol = "`group`"
		logKeyCol = "`key`"
	}
}

// InitColumnNames sets the dialect-quoted column names the SQL builders
// interpolate (commonKeyCol and friends). InitDB calls it; a test that assigns
// DB/LOG_DB directly must call it too, because an empty column name produces
// `WHERE  = ?` and every query built from it then fails with a SQL syntax
// error rather than a useful message.
func InitColumnNames() {
	initCol()
}

var DB *gorm.DB

var LOG_DB *gorm.DB

func CheckSetup() {
	setup := GetSetup()
	if setup == nil {
		// No setup record exists, check if we have a root user
		if RootUserExists() {
			common.SysLog("system is not initialized, but root user exists")
			// Create setup record
			// 固定主键哨兵行：与 InitializeSystem 同一个口径，避免自增 id 让
			// 「只能初始化一次」失去唯一约束的落点。
			newSetup := Setup{
				ID:            SetupSingletonID,
				Version:       common.Version,
				InitializedAt: time.Now().Unix(),
			}
			err := DB.Create(&newSetup).Error
			if err != nil {
				common.SysLog("failed to create setup record: " + err.Error())
			}
			constant.Setup = true
		} else {
			common.SysLog("system is not initialized and no root user exists")
			constant.Setup = false
		}
	} else {
		// Setup record exists, system is initialized
		common.SysLog("system is already initialized at: " + time.Unix(setup.InitializedAt, 0).String())
		constant.Setup = true
	}
}

func isClickHouseDSN(dsn string) bool {
	return strings.HasPrefix(dsn, "clickhouse://") ||
		strings.HasPrefix(dsn, "tcp://") ||
		strings.HasPrefix(dsn, "http://") ||
		strings.HasPrefix(dsn, "https://")
}

func normalizeClickHouseDSN(dsn string) string {
	parsed, err := url.Parse(dsn)
	if err != nil || parsed.Scheme != "https" {
		return dsn
	}
	query := parsed.Query()
	if _, ok := query["secure"]; !ok {
		query.Set("secure", "true")
		parsed.RawQuery = query.Encode()
	}
	return parsed.String()
}

func chooseDB(envName string, isLog bool) (*gorm.DB, common.DatabaseType, error) {
	dsn := os.Getenv(envName)
	if dsn != "" {
		if isClickHouseDSN(dsn) {
			if !isLog {
				return nil, "", fmt.Errorf("%s does not support ClickHouse; use SQLite, MySQL, or PostgreSQL for the primary database and LOG_SQL_DSN for ClickHouse logs", envName)
			}
			common.SysLog("using ClickHouse as log database")
			db, err := gorm.Open(clickhouse.Open(normalizeClickHouseDSN(dsn)), newGormConfig(false))
			return db, common.DatabaseTypeClickHouse, err
		}
		if strings.HasPrefix(dsn, "postgres://") || strings.HasPrefix(dsn, "postgresql://") {
			// Use PostgreSQL
			common.SysLog("using PostgreSQL as database")
			// 同时关闭 pgx 隐式与 GORM 显式预处理语句:命名 prepared statement 与
			// 事务池代理(PgBouncer/Neon/Supabase)不兼容,会触发 FATAL 08P01/42P05。
			db, err := gorm.Open(postgresMigrationDialector{postgres.Dialector{Config: &postgres.Config{
				DSN:                  dsn,
				PreferSimpleProtocol: true,
			}}}, newGormConfig(false))
			return db, common.DatabaseTypePostgreSQL, err
		}
		if strings.HasPrefix(dsn, "local") {
			common.SysLog("SQL_DSN not set, using SQLite as database")
			db, err := gorm.Open(sqlite.Open(common.SQLitePath), newGormConfig(true))
			return db, common.DatabaseTypeSQLite, err
		}
		// Use MySQL
		common.SysLog("using MySQL as database")
		// check parseTime
		if !strings.Contains(dsn, "parseTime") {
			if strings.Contains(dsn, "?") {
				dsn += "&parseTime=true"
			} else {
				dsn += "?parseTime=true"
			}
		}
		db, err := gorm.Open(mysqlMigrationDialector{mysql.Dialector{Config: &mysql.Config{DSN: dsn}}}, newGormConfig(true))
		return db, common.DatabaseTypeMySQL, err
	}
	// Use SQLite
	common.SysLog("SQL_DSN not set, using SQLite as database")
	db, err := gorm.Open(sqlite.Open(common.SQLitePath), newGormConfig(true))
	return db, common.DatabaseTypeSQLite, err
}

func InitDB() (err error) {
	db, dbType, err := chooseDB("SQL_DSN", false)
	if err == nil {
		common.SetMainDatabaseType(dbType)
		if os.Getenv("LOG_SQL_DSN") == "" {
			common.SetLogDatabaseType(dbType)
		}
		initCol()
		if common.DebugEnabled {
			db = db.Debug()
		}
		DB = db
		// MySQL charset/collation startup check: ensure Chinese-capable charset
		if common.UsingMainDatabase(common.DatabaseTypeMySQL) {
			if err := checkMySQLChineseSupport(DB); err != nil {
				panic(err)
			}
		}
		if err := ensureUserQuotaColumns(DB, common.MainDatabaseType()); err != nil {
			return err
		}
		sqlDB, err := DB.DB()
		if err != nil {
			return err
		}
		sqlDB.SetMaxIdleConns(common.GetEnvOrDefault("SQL_MAX_IDLE_CONNS", 100))
		sqlDB.SetMaxOpenConns(common.GetEnvOrDefault("SQL_MAX_OPEN_CONNS", 1000))
		sqlDB.SetConnMaxLifetime(time.Second * time.Duration(common.GetEnvOrDefault("SQL_MAX_LIFETIME", 60)))

		if !common.IsMasterNode {
			return nil
		}
		if common.UsingMainDatabase(common.DatabaseTypeMySQL) {
			//_, _ = sqlDB.Exec("ALTER TABLE channels MODIFY model_mapping TEXT;") // TODO: delete this line when most users have upgraded
		}
		common.SysLog("database migration started")
		err = migrateDB()
		return err
	} else {
		common.FatalLog(err)
	}
	return err
}

// runLogCacheTokenBackfillOnce 把历史日志的缓存用量从 other 的 JSON 提升为独立列。
//
// 缓存用量原本只存在于 other 的 JSON 文本里，SQL 无法跨库聚合（json_extract 语法
// 各库不同，且 MySQL/PostgreSQL 对非法 JSON 直接报错），所以所有统计接口都拿不到
// 缓存维度。提升为独立列后，升级前的历史行必须回填一次，否则在统计里恒为 0，
// 看起来像「这台实例从没命中过缓存」。
//
// ⚠️ 两处调用点都不能省，且都必须在 LOG_DB 就绪之后：
//   - LOG_SQL_DSN 为空（默认 SQLite）时，InitLogDB 走第一条分支，**不会调用
//     migrateLOGDB()**，Log{} 的列是由 migrateDB() 的 AutoMigrate 列表建的。
//     挂在 migrateLOGDB 里会永远不执行（实测踩到）。
//   - LOG_SQL_DSN 非空时列由 migrateLOGDB() 建，必须在那条分支之后回填。
//
// ⚠️ 判据不能用「建列前 HasColumn 是否为 false」：默认分支下 DB 与 LOG_DB 是同一个
// 连接，migrateDB() 早已把列建好，HasColumn 恒为 true，回填会被静默跳过。
// 因此用 options 表里的持久标记，保证只跑一次（避免每次启动全表扫描）。
func runLogCacheTokenBackfillOnce() {
	if !common.IsMasterNode {
		return
	}
	if logCacheTokenBackfillDone() {
		return
	}
	if backfillLogCacheTokenColumns() {
		markLogCacheTokenBackfillDone()
	}
}

func InitLogDB() (err error) {
	if os.Getenv("LOG_SQL_DSN") == "" {
		LOG_DB = DB
		common.SetLogDatabaseType(common.MainDatabaseType())
		initCol()
		if common.IsMasterNode {
			if err := MigrateAuditLogs(); err != nil {
				return err
			}
		}
		runLogCacheTokenBackfillOnce()
		return
	}
	db, dbType, err := chooseDB("LOG_SQL_DSN", true)
	if err == nil {
		common.SetLogDatabaseType(dbType)
		initCol()
		if common.DebugEnabled {
			db = db.Debug()
		}
		LOG_DB = db
		// If log DB is MySQL, also ensure Chinese-capable charset
		if common.UsingLogDatabase(common.DatabaseTypeMySQL) {
			if err := checkMySQLChineseSupport(LOG_DB); err != nil {
				panic(err)
			}
		}
		sqlDB, err := LOG_DB.DB()
		if err != nil {
			return err
		}
		sqlDB.SetMaxIdleConns(common.GetEnvOrDefault("SQL_MAX_IDLE_CONNS", 100))
		sqlDB.SetMaxOpenConns(common.GetEnvOrDefault("SQL_MAX_OPEN_CONNS", 1000))
		sqlDB.SetConnMaxLifetime(time.Second * time.Duration(common.GetEnvOrDefault("SQL_MAX_LIFETIME", 60)))

		if !common.IsMasterNode {
			return nil
		}
		common.SysLog("database migration started")
		if err := migrateLOGDB(); err != nil {
			return err
		}
		runLogCacheTokenBackfillOnce()
		return nil
	} else {
		common.FatalLog(err)
	}
	return err
}

var userQuotaColumns = []string{"quota", "used_quota", "aff_quota", "aff_history"}

// ensureUserQuotaColumns rejects a legacy 32-bit wallet schema before any
// migrations run. The 64-bit-only build intentionally does not auto-upgrade
// an existing wallet; operators must migrate it explicitly before starting.
func ensureUserQuotaColumns(db *gorm.DB, dbType common.DatabaseType) error {
	if common.GetEnvOrDefaultBool("SKIP_64BIT_QUOTA_SCHEMA_CHECK", false) {
		common.SysLog("SKIP_64BIT_QUOTA_SCHEMA_CHECK=true; skipping user quota schema check")
		return nil
	}
	if db == nil || dbType == common.DatabaseTypeSQLite {
		return nil
	}
	if !db.Migrator().HasTable(&User{}) {
		return nil
	}
	columnTypes, err := db.Migrator().ColumnTypes(&User{})
	if err != nil {
		return fmt.Errorf("failed to inspect users schema: %w", err)
	}
	for _, expected := range userQuotaColumns {
		for _, actual := range columnTypes {
			if !strings.EqualFold(actual.Name(), expected) {
				continue
			}
			dataType := actual.DatabaseTypeName()
			if !is64BitIntegerType(dbType, dataType) {
				return fmt.Errorf("users.%s uses %s; 32-bit is not supported", expected, dataType)
			}
		}
	}
	return nil
}

func is64BitIntegerType(dbType common.DatabaseType, dataType string) bool {
	normalized := strings.ToLower(strings.TrimSpace(dataType))
	switch dbType {
	case common.DatabaseTypeMySQL:
		return normalized == "bigint" || normalized == "unsigned bigint" || normalized == "bigint unsigned"
	case common.DatabaseTypePostgreSQL:
		return normalized == "bigint" || normalized == "int8"
	default:
		return false
	}
}

func migrateDB() error {
	if err := migrateTokenKeyUniqueness(DB); err != nil {
		return err
	}
	if err := migratePrefillGroupUniqueness(DB); err != nil {
		return err
	}
	// Migrate price_amount column from float/double to decimal(10,6) for existing tables.
	// Failure aborts startup instead of silently leaving a wrong column type.
	if err := migrateSubscriptionPlanPriceAmount(); err != nil {
		return fmt.Errorf("migrate subscription plan price_amount: %w", err)
	}
	// Migrate model_limits column from varchar to text for existing tables
	if err := migrateTokenModelLimitsToText(); err != nil {
		return err
	}
	if err := migrateOptionPrimaryKey(DB); err != nil {
		// A failed rebuild can leave duplicate/ambiguous configuration rows.
		// Continuing startup would allow different instances to load different
		// payment/security settings, so this migration is a hard startup gate.
		return fmt.Errorf("failed to migrate options primary key: %w", err)
	}
	// 必须在下方AutoMigrate 建 idx_qdt_agg_unique 唯一索引【之前】去重：
	// 存量库若已有同一聚合键的多行（多实例刷盘、或旧的「先查后写」在竞态下双写），
	// 建索引会因约束冲突失败，把启动卡死。去重累加统计量后只保留一行，不丢数据。
	dedupeQuotaDataAggregatesOnce()
	// The channel price identity now includes provider, region and deployment.
	// Merge any duplicate identity rows and drop the legacy (channel, model)
	// unique index before AutoMigrate creates the new one.
	if err := PrepareChannelModelPricingIdentity(DB); err != nil {
		return fmt.Errorf("failed to prepare channel pricing identity: %w", err)
	}
	// P0 价格条件身份：回填显式维度列与稳定条件键，再交给 AutoMigrate 维持索引。
	if err := PrepareChannelPricingDimensions(DB); err != nil {
		return fmt.Errorf("failed to prepare channel pricing dimensions: %w", err)
	}

	err := DB.AutoMigrate(
		&Channel{},
		&ChannelSetting{},
		&ChannelSettingIDCounter{},
		&ModelSetting{},
		&ModelSettingVendor{},
		&ModelSettingVendorMergeRule{},
		&Token{},
		&User{},
		&UserSession{},
		&AuthFlow{},
		&ExternalIdentityClaim{},
		&PasskeyCredential{},
		&Option{},
		&LoginEncryptionKey{},
		&Redemption{},
		&Ability{},
		&Log{},
		&Midjourney{},
		&MidjourneyRefundOperation{},
		&MidjourneyRefundOutbox{},
		&MidjourneyRefundLogReceipt{},
		&TopUp{},
		&QuotaData{},
		&Task{},
		&TaskPlugin{},
		&ChannelModelPricing{},
		&ChannelPricingHistory{},
		&ChannelPricingReview{},
		&PurchaseCostAudit{},
		&PricingRelease{},
		&PriceUpdateRun{},
		&BillingPriceSnapshot{},
		&PricingComparisonShadowDiff{},
		&PricingCacheEpochRow{},
		&BillingSnapshotAnomaly{},
		&BillingCostBreakdown{},
		&BillingFinancialLedger{},
		&BillingExchangeRate{},
		&ChannelSyncState{},
		&UpstreamBillingInvoice{},
		&Model{},
		&ModelDimensionFillAudit{},
		&Vendor{},
		&VendorMergeRule{},
		&PrefillGroup{},
		&ModelPrefillGroup{},
		&Setup{},
		&Organization{},
		&RefundIntent{},
		&TwoFA{},
		&TwoFABackupCode{},
		&Checkin{},
		&SubscriptionOrder{},
		&UserSubscription{},
		&SubscriptionPreConsumeRecord{},
		&CustomOAuthProvider{},
		&UserOAuthBinding{},
		&PerfMetric{},
		&SystemInstance{},
		&SystemTask{},
		&SystemTaskLock{},
		&CasbinRule{},
		&AuthzRole{},
		&UserAccessToken{},
		&EmailQuotaUsage{},
		&UpstreamMonitorTask{},
		&UpstreamMonitorReport{},
		// 优特-Bailian 价格镜像体系 V2 的 L1 镜像表与可选 L4/L0b 表。
		&BailianSnapshot{},
		&BailianPriceSpec{},
		&BailianPriceEntry{},
		&BailianPriceComponent{},
		&BailianFreeQuota{},
		&BailianRuleSet{},
		&BailianRawCell{},
		&BailianUterPriceOverride{},
		&BailianBillingSource{},
	)
	if err != nil {
		return err
	}
	// Versioned schema migrations (the real top_ups.user_id FK, the reversible
	// index upgrade) run right after AutoMigrate has created/updated the base
	// tables and before any other startup step. See model/schema_migrations.go
	// and model/MIGRATION-INVENTORY.md. A failed migration aborts startup.
	if err := MigrateSchemaUp(DB); err != nil {
		return fmt.Errorf("versioned schema migration failed: %w", err)
	}
	// Move the five Uter-owned branded channels out of the legacy 64-68 range
	// before any scheduler/pricing/autoupdate migration reads channel types.
	// Existing rows keep their IDs, groups and credentials; only type changes.
	if _, err := MigrateUterCustomChannelTypes(DB); err != nil {
		return fmt.Errorf("uter branded channel type remap failed: %w", err)
	}
	// 精确金额/汇率字段回填：只填空、不覆盖。历史 float64 汇率转成 decimal
	// 是近似值（非原始精度），报告在 MigrateFXDecimalFields 返回。任何失败
	// 中止启动，避免新计算路径读到半迁移的数据。
	if _, err := MigrateFXDecimalFields(DB); err != nil {
		return fmt.Errorf("fx decimal migration failed: %w", err)
	}
	// §10.6：历史证据的 Dimension Map 迁成 EvidenceKey Map。身份不明的旧
	// 证据降为 NEEDS_REVIEW 并保留原始内容；迁移返回前后数量对照。失败
	// 中止启动，避免同一模型的多档价格继续互相覆盖。
	if _, err := MigrateOfficialEvidenceKeys(DB); err != nil {
		return fmt.Errorf("official evidence identity migration failed: %w", err)
	}
	// Apply the approved automatic-update defaults (10-minute price cadences,
	// Uter-owned relays mirror upstream models) to pre-existing channels before
	// any scheduler can run against stale data. Channel groups are operator-owned
	// and deliberately left untouched.
	if err := MigrateChannelAutoupdateDefaults(DB); err != nil {
		return fmt.Errorf("channel autoupdate defaults migration failed: %w", err)
	}
	// Monitoring is opt-in. Convert historical tasks to manual once, before any
	// scheduler can pick them up, while leaving later explicit enables intact.
	if err := MigrateUpstreamMonitorTasksToManual(DB); err != nil {
		return fmt.Errorf("failed to migrate upstream monitor tasks to manual: %w", err)
	}
	// Backfill explicit price ownership before the review gate and before any
	// sync can run against historical rows. Source labels stay as audit data.
	if err := PrepareChannelModelPricingOwner(DB); err != nil {
		return fmt.Errorf("failed to backfill channel pricing owner: %w", err)
	}
	// Enforce the price-review hard gate on every startup: a historical
	// automatic sale price attached to a review-only record must never stay
	// billable after a deploy.
	if cleared, gateErr := EnforcePricingReviewGate(); gateErr != nil {
		common.SysError(fmt.Sprintf("enforce pricing review gate failed: %v", gateErr))
	} else if cleared > 0 {
		common.SysLog(fmt.Sprintf("pricing review gate cleared %d automatic sale prices", cleared))
	}
	if err := InitializeUserAuthVersions(); err != nil {
		return err
	}
	// 邮箱回填必须排在 AutoMigrate 之后（users 表已存在），且要在任何按邮箱查用户
	// 的请求之前完成——它决定了查询走等值比较还是 LOWER() 兜底。
	if err := migrateUserEmailNormalization(DB); err != nil {
		return err
	}
	// 模型图标回填同样排在 AutoMigrate 之后：models 表已就绪，且要在定价广场与
	// 管理端列表读模型元数据之前完成，否则首屏仍会显示首字母占位。
	if err := migrateModelIcons(DB); err != nil {
		return err
	}
	// seedance 短名模型的内置描述回填：这批渠道私有模型官方目录与上游都不
	// 认识，描述补全链路在缺少 LLM 配置时会留空，卡片显示「暂无描述。」。
	// 排在 AutoMigrate 之后（models.descriptions 列已就绪），且只补空白，
	// 不覆盖运营手填内容。
	if err := migrateSeedanceDescriptions(DB); err != nil {
		return err
	}
	// 模型设置页的独立厂商表：仅在空表时从 vendors 复制一份初始数据，
	// 之后两页的增删改各自独立，不再互相覆盖。
	if err := SeedModelSettingVendors(); err != nil {
		return err
	}
	// Model prefill groups now live in their own table; carry over the rows the
	// shared table used to hold for the Models / Model Settings pages.
	if err := MigrateModelPrefillGroups(); err != nil {
		return fmt.Errorf("migrate model prefill groups: %w", err)
	}
	if err := EnsureLegacyAccessTokenRetireAt(common.GetTimestamp()); err != nil {
		return fmt.Errorf("initialize legacy access token deadline: %w", err)
	}
	if err := InitializeExternalIdentityClaims(); err != nil {
		return err
	}
	if common.UsingMainDatabase(common.DatabaseTypeSQLite) {
		if err := ensureSubscriptionPlanTableSQLite(); err != nil {
			return err
		}
	} else {
		if err := DB.AutoMigrate(&SubscriptionPlan{}); err != nil {
			return err
		}
	}
	return nil
}

func migrateLOGDB() error {
	if err := MigrateAuditLogs(); err != nil {
		return err
	}
	if common.UsingLogDatabase(common.DatabaseTypeClickHouse) {
		return migrateClickHouseLogDB()
	}
	if err := LOG_DB.AutoMigrate(&Log{}, &MidjourneyRefundLogReceipt{}); err != nil {
		return err
	}
	// AutoMigrate 只建不删：存量库里被复合索引覆盖的单列索引要在这里补删，
	// 否则 logs 这棵最热的写入表会一直背着多余的写放大。失败不拦启动。
	if err := migrateLogIndexRedundancy(LOG_DB); err != nil {
		common.SysError("failed to drop redundant log indexes: " + err.Error())
	}
	return nil
}

// logCacheTokensBackfillKey 是回填的持久标记，写在 options 表里。
//
// 这里刻意不走 UpdateOption：迁移发生在 InitOptionMap 之前，UpdateOption 末尾的
// updateOptionMap 会去写尚未初始化的内存表。直接写库更安全，InitOptionMap 之后
// 也会自然把它加载进内存。
const logCacheTokensBackfillKey = "log_cache_tokens_backfilled"

func logCacheTokenBackfillDone() bool {
	if DB == nil {
		return false
	}
	var value string
	err := DB.Table("options").Where("key = ?", logCacheTokensBackfillKey).Limit(1).Pluck("value", &value).Error
	return err == nil && value == "1"
}

func markLogCacheTokenBackfillDone() {
	if DB == nil {
		return
	}
	// INSERT ... SELECT ... WHERE NOT EXISTS 在 SQLite/MySQL/PostgreSQL 上通用，
	// 避免各库 upsert 语法差异（ON CONFLICT / ON DUPLICATE KEY / ON CONFLICT DO UPDATE）。
	query := fmt.Sprintf(
		"INSERT INTO options (%s, value) SELECT ?, ? WHERE NOT EXISTS (SELECT 1 FROM options WHERE %s = ?)",
		commonKeyCol, commonKeyCol)
	if err := DB.Exec(query, logCacheTokensBackfillKey, "1", logCacheTokensBackfillKey).Error; err != nil {
		common.SysLog(fmt.Sprintf("Warning: failed to record log cache token backfill marker: %v", err))
	}
}

// backfillLogCacheTokenColumns 把 other JSON 里的缓存用量写回独立列。
//
// 各库对非法 JSON 的处理不同：SQLite 的 json_extract 返回 NULL（安全），
// MySQL 的 JSON_EXTRACT 直接报错（必须先 JSON_VALID 过滤），PostgreSQL 的
// ::jsonb 强转同样报错（用正则先挡一道）。因此三条语句分开写。
// 失败只记日志、不影响启动——回填是展示增强，不是正确性依赖。
func backfillLogCacheTokenColumns() bool {
	if !LOG_DB.Migrator().HasColumn(&Log{}, "cache_write_tokens") {
		return false
	}
	var readExpr, writeExpr, guard string
	switch common.LogDatabaseType() {
	case common.DatabaseTypeSQLite:
		readExpr = "COALESCE(json_extract(other, '$.cache_tokens'), 0)"
		writeExpr = "COALESCE(json_extract(other, '$.cache_write_tokens'), json_extract(other, '$.cache_creation_tokens'), 0)"
		guard = ""
	case common.DatabaseTypeMySQL:
		readExpr = "COALESCE(JSON_EXTRACT(other, '$.cache_tokens'), 0)"
		writeExpr = "COALESCE(JSON_EXTRACT(other, '$.cache_write_tokens'), JSON_EXTRACT(other, '$.cache_creation_tokens'), 0)"
		guard = " AND JSON_VALID(other)"
	case common.DatabaseTypePostgreSQL:
		readExpr = "COALESCE((other::jsonb->>'cache_tokens')::int, 0)"
		writeExpr = "COALESCE((other::jsonb->>'cache_write_tokens')::int, (other::jsonb->>'cache_creation_tokens')::int, 0)"
		guard = " AND other ~ '^\\s*\\{'"
	default:
		return false
	}
	sql := fmt.Sprintf(
		"UPDATE logs SET cache_read_tokens = %s, cache_write_tokens = %s "+
			"WHERE other IS NOT NULL AND other <> '' AND cache_read_tokens = 0 AND cache_write_tokens = 0%s",
		readExpr, writeExpr, guard)
	result := LOG_DB.Exec(sql)
	if result.Error != nil {
		common.SysLog(fmt.Sprintf("Warning: failed to backfill log cache token columns: %v", result.Error))
		return false
	}
	common.SysLog(fmt.Sprintf("backfilled log cache token columns: %d rows", result.RowsAffected))
	return true
}

func migrateClickHouseLogDB() error {
	ttlDays := clickHouseLogTTLDays()
	if err := LOG_DB.Exec(clickHouseLogCreateTableSQL(ttlDays)).Error; err != nil {
		return err
	}
	return syncClickHouseLogTTL(ttlDays)
}

func clickHouseLogTTLDays() int {
	ttlDays := common.GetEnvOrDefault("LOG_SQL_CLICKHOUSE_TTL_DAYS", 0)
	if ttlDays < 0 {
		return 0
	}
	return ttlDays
}

func clickHouseLogTTLExpression(ttlDays int) string {
	if ttlDays <= 0 {
		return ""
	}
	return fmt.Sprintf("toDateTime(created_at) + INTERVAL %d DAY DELETE", ttlDays)
}

func clickHouseLogTTLClause(ttlDays int) string {
	expression := clickHouseLogTTLExpression(ttlDays)
	if expression == "" {
		return ""
	}
	return "\nTTL " + expression
}

func clickHouseLogCreateTableSQL(ttlDays int) string {
	return fmt.Sprintf(`
CREATE TABLE IF NOT EXISTS logs (
	id Int64 DEFAULT 0,
	user_id Int32 DEFAULT 0,
	created_at Int64 DEFAULT 0,
	type Int32 DEFAULT 0,
	content String DEFAULT '',
	username String DEFAULT '',
	token_name String DEFAULT '',
	model_name String DEFAULT '',
	quota Int32 DEFAULT 0,
	prompt_tokens Int32 DEFAULT 0,
	completion_tokens Int32 DEFAULT 0,
	use_time Int32 DEFAULT 0,
	is_stream UInt8 DEFAULT 0,
	channel_id Int32 DEFAULT 0,
	token_id Int32 DEFAULT 0,
	`+"`group`"+` String DEFAULT '',
	ip String DEFAULT '',
	request_id String DEFAULT '',
	upstream_request_id String DEFAULT '',
	other String DEFAULT ''
)
ENGINE = MergeTree()
PARTITION BY toYYYYMM(toDateTime(created_at))
ORDER BY (created_at, request_id)%s`, clickHouseLogTTLClause(ttlDays))
}

func syncClickHouseLogTTL(ttlDays int) error {
	expression := clickHouseLogTTLExpression(ttlDays)
	if expression != "" {
		return LOG_DB.Exec("ALTER TABLE logs MODIFY TTL " + expression).Error
	}

	hasTTL, err := clickHouseLogTableHasTTL()
	if err != nil {
		return err
	}
	if !hasTTL {
		return nil
	}
	return LOG_DB.Exec("ALTER TABLE logs REMOVE TTL").Error
}

func clickHouseLogTableHasTTL() (bool, error) {
	var createTableSQL string
	if err := LOG_DB.Raw("SHOW CREATE TABLE logs").Scan(&createTableSQL).Error; err != nil {
		return false, err
	}
	return clickHouseCreateTableHasTTL(createTableSQL), nil
}

func clickHouseCreateTableHasTTL(createTableSQL string) bool {
	upperSQL := strings.ToUpper(createTableSQL)
	return strings.Contains(upperSQL, "\nTTL ") || strings.Contains(upperSQL, " TTL ")
}

type sqliteColumnDef struct {
	Name string
	DDL  string
}

func ensureSubscriptionPlanTableSQLite() error {
	if !common.UsingMainDatabase(common.DatabaseTypeSQLite) {
		return nil
	}
	tableName := "subscription_plans"
	if !DB.Migrator().HasTable(tableName) {
		createSQL := `CREATE TABLE ` + "`" + tableName + "`" + ` (
` + "`id`" + ` integer,
` + "`title`" + ` varchar(128) NOT NULL,
` + "`subtitle`" + ` varchar(255) DEFAULT '',
` + "`price_amount`" + ` decimal(10,6) NOT NULL,
` + "`currency`" + ` varchar(8) NOT NULL DEFAULT 'USD',
` + "`duration_unit`" + ` varchar(16) NOT NULL DEFAULT 'month',
` + "`duration_value`" + ` integer NOT NULL DEFAULT 1,
` + "`custom_seconds`" + ` bigint NOT NULL DEFAULT 0,
` + "`enabled`" + ` numeric DEFAULT 1,
` + "`sort_order`" + ` integer DEFAULT 0,
` + "`allow_balance_pay`" + ` numeric DEFAULT 1,
` + "`allow_wallet_overflow`" + ` numeric DEFAULT 1,
` + "`stripe_price_id`" + ` varchar(128) DEFAULT '',
` + "`creem_product_id`" + ` varchar(128) DEFAULT '',
` + "`waffo_pancake_product_id`" + ` varchar(128) DEFAULT '',
` + "`max_purchase_per_user`" + ` integer DEFAULT 0,
` + "`upgrade_group`" + ` varchar(64) DEFAULT '',
` + "`downgrade_group`" + ` varchar(64) DEFAULT '',
` + "`allowed_channel_models`" + ` text DEFAULT '',
` + "`total_amount`" + ` bigint NOT NULL DEFAULT 0,
` + "`quota_reset_period`" + ` varchar(16) DEFAULT 'never',
` + "`quota_reset_custom_seconds`" + ` bigint DEFAULT 0,
` + "`created_at`" + ` bigint,
` + "`updated_at`" + ` bigint,
PRIMARY KEY (` + "`id`" + `)
)`
		return DB.Exec(createSQL).Error
	}
	var cols []struct {
		Name string `gorm:"column:name"`
	}
	if err := DB.Raw("PRAGMA table_info(`" + tableName + "`)").Scan(&cols).Error; err != nil {
		return err
	}
	existing := make(map[string]struct{}, len(cols))
	for _, c := range cols {
		existing[c.Name] = struct{}{}
	}
	required := []sqliteColumnDef{
		{Name: "title", DDL: "`title` varchar(128) NOT NULL"},
		{Name: "subtitle", DDL: "`subtitle` varchar(255) DEFAULT ''"},
		{Name: "price_amount", DDL: "`price_amount` decimal(10,6) NOT NULL"},
		{Name: "currency", DDL: "`currency` varchar(8) NOT NULL DEFAULT 'USD'"},
		{Name: "duration_unit", DDL: "`duration_unit` varchar(16) NOT NULL DEFAULT 'month'"},
		{Name: "duration_value", DDL: "`duration_value` integer NOT NULL DEFAULT 1"},
		{Name: "custom_seconds", DDL: "`custom_seconds` bigint NOT NULL DEFAULT 0"},
		{Name: "enabled", DDL: "`enabled` numeric DEFAULT 1"},
		{Name: "sort_order", DDL: "`sort_order` integer DEFAULT 0"},
		{Name: "allow_balance_pay", DDL: "`allow_balance_pay` numeric DEFAULT 1"},
		{Name: "allow_wallet_overflow", DDL: "`allow_wallet_overflow` numeric DEFAULT 1"},
		{Name: "stripe_price_id", DDL: "`stripe_price_id` varchar(128) DEFAULT ''"},
		{Name: "creem_product_id", DDL: "`creem_product_id` varchar(128) DEFAULT ''"},
		{Name: "waffo_pancake_product_id", DDL: "`waffo_pancake_product_id` varchar(128) DEFAULT ''"},
		{Name: "max_purchase_per_user", DDL: "`max_purchase_per_user` integer DEFAULT 0"},
		{Name: "upgrade_group", DDL: "`upgrade_group` varchar(64) DEFAULT ''"},
		{Name: "downgrade_group", DDL: "`downgrade_group` varchar(64) DEFAULT ''"},
		{Name: "allowed_channel_models", DDL: "`allowed_channel_models` text DEFAULT ''"},
		{Name: "total_amount", DDL: "`total_amount` bigint NOT NULL DEFAULT 0"},
		{Name: "quota_reset_period", DDL: "`quota_reset_period` varchar(16) DEFAULT 'never'"},
		{Name: "quota_reset_custom_seconds", DDL: "`quota_reset_custom_seconds` bigint DEFAULT 0"},
		{Name: "created_at", DDL: "`created_at` bigint"},
		{Name: "updated_at", DDL: "`updated_at` bigint"},
	}
	for _, col := range required {
		if _, ok := existing[col.Name]; ok {
			continue
		}
		if err := DB.Exec("ALTER TABLE `" + tableName + "` ADD COLUMN " + col.DDL).Error; err != nil {
			return err
		}
	}
	return nil
}

// migrateTokenModelLimitsToText migrates model_limits column from varchar(1024) to text
// This is safe to run multiple times - it checks the column type first
func migrateTokenModelLimitsToText() error {
	// SQLite uses type affinity, so TEXT and VARCHAR are effectively the same — no migration needed
	if common.UsingMainDatabase(common.DatabaseTypeSQLite) {
		return nil
	}

	tableName := "tokens"
	columnName := "model_limits"

	if !DB.Migrator().HasTable(tableName) {
		return nil
	}

	if !DB.Migrator().HasColumn(&Token{}, columnName) {
		return nil
	}

	var alterSQL string
	if common.UsingMainDatabase(common.DatabaseTypePostgreSQL) {
		var dataType string
		if err := DB.Raw(`SELECT data_type FROM information_schema.columns
			WHERE table_schema = current_schema() AND table_name = ? AND column_name = ?`,
			tableName, columnName).Scan(&dataType).Error; err != nil {
			common.SysLog(fmt.Sprintf("Warning: failed to query metadata for %s.%s: %v", tableName, columnName, err))
		} else if dataType == "text" {
			return nil
		}
		alterSQL = fmt.Sprintf(`ALTER TABLE %s ALTER COLUMN %s TYPE text`, tableName, columnName)
	} else if common.UsingMainDatabase(common.DatabaseTypeMySQL) {
		var columnType string
		if err := DB.Raw(`SELECT COLUMN_TYPE FROM information_schema.columns
				WHERE table_schema = DATABASE() AND table_name = ? AND column_name = ?`,
			tableName, columnName).Scan(&columnType).Error; err != nil {
			common.SysLog(fmt.Sprintf("Warning: failed to query metadata for %s.%s: %v", tableName, columnName, err))
		} else if strings.ToLower(columnType) == "text" {
			return nil
		}
		alterSQL = fmt.Sprintf("ALTER TABLE %s MODIFY COLUMN %s text", tableName, columnName)
	} else {
		return nil
	}

	if alterSQL != "" {
		if err := DB.Exec(alterSQL).Error; err != nil {
			return fmt.Errorf("failed to migrate %s.%s to text: %w", tableName, columnName, err)
		}
		common.SysLog(fmt.Sprintf("Successfully migrated %s.%s to text", tableName, columnName))
	}
	return nil
}

// migrateSubscriptionPlanPriceAmount migrates price_amount column from float/double to decimal(10,6).
// It returns an error (instead of only logging) when it cannot safely complete, so startup is
// blocked rather than silently leaving an inconsistent column type.
//
// Safety notes:
//   - Idempotent: skips when the column is already exactly decimal(10,6).
//   - For PostgreSQL it also verifies numeric precision/scale (not just that the type is "numeric"),
//     because a column typed numeric(20,2) or bare numeric would otherwise be left un-normalized.
//   - It pre-checks that existing values fit decimal(10,6) (absolute value < 10000) before altering,
//     so a value that would overflow/truncate the new type aborts startup instead of corrupting data.
func migrateSubscriptionPlanPriceAmount() error {
	// SQLite doesn't support ALTER COLUMN, and its type affinity handles this automatically
	// Skip early to avoid GORM parsing the existing table DDL which may cause issues
	if common.UsingMainDatabase(common.DatabaseTypeSQLite) {
		return nil
	}

	tableName := "subscription_plans"
	columnName := "price_amount"

	// Check if table exists first
	if !DB.Migrator().HasTable(tableName) {
		return nil
	}

	// Check if column exists
	if !DB.Migrator().HasColumn(&SubscriptionPlan{}, columnName) {
		return nil
	}

	needsAlter := false

	if common.UsingMainDatabase(common.DatabaseTypePostgreSQL) {
		var dataType, numericPrecision, numericScale string
		if err := DB.Raw(`SELECT data_type, numeric_precision, numeric_scale
			FROM information_schema.columns
			WHERE table_schema = current_schema() AND table_name = ? AND column_name = ?`,
			tableName, columnName).Row().Scan(&dataType, &numericPrecision, &numericScale); err != nil {
			return fmt.Errorf("query metadata for %s.%s: %w", tableName, columnName, err)
		}
		// Skip only when exactly decimal(10,6); other numeric variants get re-normalized.
		if dataType == "numeric" && numericPrecision == "10" && numericScale == "6" {
			return nil
		}
		needsAlter = true
	} else if common.UsingMainDatabase(common.DatabaseTypeMySQL) {
		var columnType string
		if err := DB.Raw(`SELECT COLUMN_TYPE FROM information_schema.columns
				WHERE table_schema = DATABASE() AND table_name = ? AND column_name = ?`,
			tableName, columnName).Scan(&columnType).Error; err != nil {
			return fmt.Errorf("query metadata for %s.%s: %w", tableName, columnName, err)
		}
		// Skip only when exactly decimal(10,6); other decimal variants get re-normalized.
		if strings.EqualFold(columnType, "decimal(10,6)") {
			return nil
		}
		needsAlter = true
	} else {
		return nil
	}

	if !needsAlter {
		return nil
	}

	// Guard: ensure no existing value overflows decimal(10,6) (max abs = 9999.999999).
	overflow, err := priceAmountExceedsDecimal106(tableName, columnName)
	if err != nil {
		return fmt.Errorf("verify %s.%s range before migration: %w", tableName, columnName, err)
	}
	if overflow {
		return fmt.Errorf("%s.%s contains values that do not fit decimal(10,6) (absolute value must be < 10000); aborting migration to avoid data loss", tableName, columnName)
	}

	var alterSQL string
	if common.UsingMainDatabase(common.DatabaseTypePostgreSQL) {
		alterSQL = fmt.Sprintf(`ALTER TABLE %s ALTER COLUMN %s TYPE decimal(10,6) USING %s::decimal(10,6)`,
			tableName, columnName, columnName)
	} else if common.UsingMainDatabase(common.DatabaseTypeMySQL) {
		alterSQL = fmt.Sprintf("ALTER TABLE %s MODIFY COLUMN %s decimal(10,6) NOT NULL DEFAULT 0",
			tableName, columnName)
	}

	if alterSQL != "" {
		if err := DB.Exec(alterSQL).Error; err != nil {
			return fmt.Errorf("failed to migrate %s.%s to decimal(10,6): %w", tableName, columnName, err)
		}
		common.SysLog(fmt.Sprintf("Successfully migrated %s.%s to decimal(10,6)", tableName, columnName))
	}
	return nil
}

// priceAmountExceedsDecimal106 reports whether any row in tableName.columnName has an absolute
// value >= 10000, which decimal(10,6) (max 9999.999999) cannot represent. An empty table reports false.
func priceAmountExceedsDecimal106(tableName, columnName string) (bool, error) {
	var maxAbs float64
	if err := DB.Raw(fmt.Sprintf("SELECT COALESCE(MAX(ABS(%s)), 0) FROM %s", columnName, tableName)).Scan(&maxAbs).Error; err != nil {
		return false, fmt.Errorf("select max abs of %s.%s: %w", tableName, columnName, err)
	}
	return maxAbs >= 10000, nil
}

func closeDB(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	err = sqlDB.Close()
	return err
}

func CloseDB() error {
	if LOG_DB != DB {
		err := closeDB(LOG_DB)
		if err != nil {
			return err
		}
	}
	return closeDB(DB)
}

// checkMySQLChineseSupport ensures the MySQL connection and current schema
// default charset/collation can store Chinese characters. It allows common
// Chinese-capable charsets (utf8mb4, utf8, gbk, big5, gb18030) and panics otherwise.
func checkMySQLChineseSupport(db *gorm.DB) error {
	// 仅检测：当前库默认字符集/排序规则 + 各表的排序规则（隐含字符集）

	// Read current schema defaults
	var schemaCharset, schemaCollation string
	err := db.Raw("SELECT DEFAULT_CHARACTER_SET_NAME, DEFAULT_COLLATION_NAME FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = DATABASE()").Row().Scan(&schemaCharset, &schemaCollation)
	if err != nil {
		return fmt.Errorf("读取当前库默认字符集/排序规则失败 / Failed to read schema default charset/collation: %v", err)
	}

	toLower := func(s string) string { return strings.ToLower(s) }
	// Allowed charsets that can store Chinese text
	allowedCharsets := map[string]string{
		"utf8mb4": "utf8mb4_",
		"utf8":    "utf8_",
		"gbk":     "gbk_",
		"big5":    "big5_",
		"gb18030": "gb18030_",
	}
	isChineseCapable := func(cs, cl string) bool {
		csLower := toLower(cs)
		clLower := toLower(cl)
		if prefix, ok := allowedCharsets[csLower]; ok {
			if clLower == "" {
				return true
			}
			return strings.HasPrefix(clLower, prefix)
		}
		// 如果仅提供了排序规则，尝试按排序规则前缀判断
		for _, prefix := range allowedCharsets {
			if strings.HasPrefix(clLower, prefix) {
				return true
			}
		}
		return false
	}

	// 1) 当前库默认值必须支持中文
	if !isChineseCapable(schemaCharset, schemaCollation) {
		return fmt.Errorf("当前库默认字符集/排序规则不支持中文：schema(%s/%s)。请将库设置为 utf8mb4/utf8/gbk/big5/gb18030 / Schema default charset/collation is not Chinese-capable: schema(%s/%s). Please set to utf8mb4/utf8/gbk/big5/gb18030",
			schemaCharset, schemaCollation, schemaCharset, schemaCollation)
	}

	// 2) 所有物理表的排序规则（隐含字符集）必须支持中文
	type tableInfo struct {
		Name      string
		Collation *string
	}
	var tables []tableInfo
	if err := db.Raw("SELECT TABLE_NAME, TABLE_COLLATION FROM information_schema.TABLES WHERE TABLE_SCHEMA = DATABASE() AND TABLE_TYPE = 'BASE TABLE'").Scan(&tables).Error; err != nil {
		return fmt.Errorf("读取表排序规则失败 / Failed to read table collations: %v", err)
	}

	var badTables []string
	for _, t := range tables {
		// NULL 或空表示继承库默认设置，已在上面校验库默认，视为通过
		if t.Collation == nil || *t.Collation == "" {
			continue
		}
		cl := *t.Collation
		// 仅凭排序规则判断是否中文可用
		ok := false
		lower := strings.ToLower(cl)
		for _, prefix := range allowedCharsets {
			if strings.HasPrefix(lower, prefix) {
				ok = true
				break
			}
		}
		if !ok {
			badTables = append(badTables, fmt.Sprintf("%s(%s)", t.Name, cl))
		}
	}

	if len(badTables) > 0 {
		// 限制输出数量以避免日志过长
		maxShow := 20
		shown := badTables
		if len(shown) > maxShow {
			shown = shown[:maxShow]
		}
		return fmt.Errorf(
			"存在不支持中文的表，请修复其排序规则/字符集。示例（最多展示 %d 项）：%v / Found tables not Chinese-capable. Please fix their collation/charset. Examples (showing up to %d): %v",
			maxShow, shown, maxShow, shown,
		)
	}
	return nil
}

var (
	lastPingTime time.Time
	pingMutex    sync.Mutex
)

func PingDB() error {
	pingMutex.Lock()
	defer pingMutex.Unlock()

	if time.Since(lastPingTime) < time.Second*10 {
		return nil
	}

	sqlDB, err := DB.DB()
	if err != nil {
		log.Printf("Error getting sql.DB from GORM: %v", err)
		return err
	}

	err = sqlDB.Ping()
	if err != nil {
		log.Printf("Error pinging DB: %v", err)
		return err
	}

	lastPingTime = time.Now()
	common.SysLog("Database pinged successfully")
	return nil
}
