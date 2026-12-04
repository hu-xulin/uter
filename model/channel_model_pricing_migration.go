package model

import (
	"fmt"
	"strings"

	"github.com/uter-ai/uter/common"
	"gorm.io/gorm"
)

const legacyChannelPricingIndex = "idx_channel_model_pricing"

// PrepareChannelModelPricingIdentity upgrades the channel price table from the
// legacy (channel, model) identity to the full upstream identity. Duplicate
// rows under the new key are merged first, because the new unique index cannot
// be created while duplicates exist. The legacy unique index is then dropped;
// AutoMigrate creates the identity index afterwards.
func PrepareChannelModelPricingIdentity(db *gorm.DB) error {
	if db == nil || !db.Migrator().HasTable(&ChannelModelPricing{}) {
		return nil
	}
	type identityGroup struct {
		ChannelId    int
		Provider     string
		Region       string
		DeploymentId string
		ModelName    string
		RowCount     int64
	}
	var groups []identityGroup
	if err := db.Model(&ChannelModelPricing{}).
		Select("channel_id, provider, region, deployment_id, model_name, COUNT(*) AS row_count").
		Group("channel_id, provider, region, deployment_id, model_name").
		Having("COUNT(*) > 1").
		Scan(&groups).Error; err != nil {
		return err
	}
	merged := 0
	for _, group := range groups {
		var rows []ChannelModelPricing
		if err := db.Where(
			"channel_id = ? AND provider = ? AND region = ? AND deployment_id = ? AND model_name = ?",
			group.ChannelId, group.Provider, group.Region, group.DeploymentId, group.ModelName,
		).Order("updated_at DESC").Order("id DESC").Find(&rows).Error; err != nil {
			return err
		}
		keeper := channelPricingIdentityKeeper(rows)
		for _, row := range rows {
			if row.Id == keeper.Id {
				continue
			}
			if err := db.Delete(&ChannelModelPricing{}, row.Id).Error; err != nil {
				return err
			}
			merged++
		}
	}
	if merged > 0 {
		common.SysLog(fmt.Sprintf(
			"channel pricing identity migration merged %d duplicate rows", merged))
	}
	if db.Migrator().HasIndex(&ChannelModelPricing{}, legacyChannelPricingIndex) {
		if err := db.Migrator().DropIndex(&ChannelModelPricing{}, legacyChannelPricingIndex); err != nil {
			return err
		}
	}
	return nil
}

// channelPricingIdentityKeeper keeps the row that billing already uses: a row
// with an operator price wins, then the most recently updated row.
func channelPricingIdentityKeeper(rows []ChannelModelPricing) ChannelModelPricing {
	for _, row := range rows {
		if row.PricingStatus == ChannelPricingStatusConfigured && row.InternalPricing != "" {
			return row
		}
	}
	return rows[0]
}

// PrepareChannelModelPricingOwner backfills the explicit ownership column for
// historical rows. Source labels remain audit data; the resulting owner is the
// single authority used by sync, review and provider-identity cleanup. Rows with
// no recognizable automatic source default to OPERATOR so a migration can never
// make an operator-entered price replaceable.
func PrepareChannelModelPricingOwner(db *gorm.DB) error {
	if db == nil || !db.Migrator().HasTable(&ChannelModelPricing{}) {
		return nil
	}
	if !db.Migrator().HasColumn(&ChannelModelPricing{}, "pricing_owner") {
		if err := db.Migrator().AddColumn(&ChannelModelPricing{}, "PricingOwner"); err != nil {
			return fmt.Errorf("add pricing_owner column: %w", err)
		}
	}
	type ownerSource struct {
		Id              int64
		PricingSource   string
		InternalPricing string
	}
	var rows []ownerSource
	if err := db.Model(&ChannelModelPricing{}).
		Where("pricing_owner IS NULL OR pricing_owner = ''").
		Select("id, pricing_source, internal_pricing").
		Find(&rows).Error; err != nil {
		return err
	}
	updated := 0
	for _, row := range rows {
		owner := PricingOwnerForSource(row.PricingSource)
		if owner == "" {
			owner = PricingOwnerForSource(internalPricingSource(row.InternalPricing))
		}
		if owner == "" {
			owner = ChannelPricingOwnerOperator
		}
		if err := db.Model(&ChannelModelPricing{}).Where("id = ?", row.Id).
			UpdateColumn("pricing_owner", owner).Error; err != nil {
			return err
		}
		updated++
	}
	const ownerIndex = "idx_channel_model_pricing_pricing_owner"
	if !db.Migrator().HasIndex(&ChannelModelPricing{}, ownerIndex) {
		if err := db.Exec(
			"CREATE INDEX idx_channel_model_pricing_pricing_owner ON channel_model_pricing(pricing_owner)",
		).Error; err != nil {
			return fmt.Errorf("create pricing_owner index: %w", err)
		}
	}
	if updated > 0 {
		common.SysLog(fmt.Sprintf("channel pricing owner migration backfilled %d rows", updated))
	}
	return nil
}

// ---------------------------------------------------------------------------
// P0 价格条件身份迁移（整改施工单第 4 章 P0-03）
// ---------------------------------------------------------------------------

const channelPricingIdentityIndex = "idx_channel_model_pricing_identity"

// channelPricingDimensionConflict is a full-identity duplicate. Such rows are
// reported and quarantined into needs_review, never silently merged by "latest
// update wins" or dropped.
type channelPricingDimensionConflict struct {
	ChannelID        int
	Provider         string
	Region           string
	DeploymentID     string
	ModelName        string
	ServiceTier      string
	ConditionKey     string
	BatchState       string
	LongContextState string
	PricingUnit      string
	PriceDimension   string
	RowCount         int64
}

// detectChannelPricingDimensionConflicts enumerates every duplicated full
// identity after the dimension columns have been backfilled.
func detectChannelPricingDimensionConflicts(db *gorm.DB) ([]channelPricingDimensionConflict, error) {
	type grouped struct {
		ChannelID        int
		Provider         string
		Region           string
		DeploymentID     string `gorm:"column:deployment_id"`
		ModelName        string
		ServiceTier      string
		ConditionKey     string
		BatchState       string
		LongContextState string
		PricingUnit      string
		PriceDimension   string
		RowCount         int64
	}
	var rows []grouped
	err := db.Model(&ChannelModelPricing{}).
		Select(strings.Join([]string{
			"channel_id", "provider", "region", "deployment_id", "model_name",
			"service_tier", "condition_key", "batch_state", "long_context_state",
			"pricing_unit", "price_dimension", "COUNT(*) AS row_count",
		}, ", ")).
		Group(strings.Join([]string{
			"channel_id", "provider", "region", "deployment_id", "model_name",
			"service_tier", "condition_key", "batch_state", "long_context_state",
			"pricing_unit", "price_dimension",
		}, ", ")).
		Having("COUNT(*) > 1").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	result := make([]channelPricingDimensionConflict, 0, len(rows))
	for _, row := range rows {
		result = append(result, channelPricingDimensionConflict{
			ChannelID: row.ChannelID, Provider: row.Provider, Region: row.Region,
			DeploymentID: row.DeploymentID, ModelName: row.ModelName,
			ServiceTier: row.ServiceTier, ConditionKey: row.ConditionKey,
			BatchState: row.BatchState, LongContextState: row.LongContextState,
			PricingUnit: row.PricingUnit, PriceDimension: row.PriceDimension,
			RowCount: row.RowCount,
		})
	}
	return result, nil
}

// PrepareChannelPricingDimensions upgrades a legacy table to the full P0
// identity. It only extracts dimensions that are explicitly present in the
// stored evidence; everything else stays UNKNOWN. Batch and LongContext are
// never inferred from a service tier, a model name, or a context length.
//
// The migration is idempotent: re-running it recomputes the deterministic
// digest from the same evidence and leaves the rows unchanged.
func PrepareChannelPricingDimensions(db *gorm.DB) error {
	if db == nil || !db.Migrator().HasTable(&ChannelModelPricing{}) {
		return nil
	}
	migrator := db.Migrator()
	columns := []string{
		"ServiceTier", "ConditionKey", "BatchState", "LongContextState",
		"PricingUnit", "PriceDimension", "PricingDimensionKey",
	}
	for _, column := range columns {
		if !migrator.HasColumn(&ChannelModelPricing{}, column) {
			if err := migrator.AddColumn(&ChannelModelPricing{}, column); err != nil {
				return fmt.Errorf("add pricing dimension column %s: %w", column, err)
			}
		}
	}

	type legacyRow struct {
		Id                int64
		Region            string
		DeploymentId      string
		Currency          string
		NormalizedPricing string
		ServiceTier       string
		ConditionKey      string
		BatchState        string
		LongContextState  string
		PricingUnit       string
		PriceDimension    string
	}
	var rows []legacyRow
	if err := db.Model(&ChannelModelPricing{}).
		Select("id, region, deployment_id, currency, normalized_pricing, service_tier, condition_key, batch_state, long_context_state, pricing_unit, price_dimension").
		Find(&rows).Error; err != nil {
		return err
	}

	// Batch/LongContext may be missing on a pre-P0 table (HasColumn above added
	// them); an empty value means UNKNOWN, never a false default. On a table
	// that already has explicit states, those states must survive re-migration.
	type dimensionUpdate struct {
		Id                  int64
		ServiceTier         string
		ConditionKey        string
		BatchState          string
		LongContextState    string
		PricingUnit         string
		PriceDimension      string
		PricingDimensionKey string
	}
	updates := make([]dimensionUpdate, 0, len(rows))
	for _, row := range rows {
		d := ChannelPricingDimensions{
			Region:         strings.TrimSpace(row.Region),
			DeploymentID:   strings.TrimSpace(row.DeploymentId),
			ServiceTier:    strings.TrimSpace(row.ServiceTier),
			ConditionKey:   strings.TrimSpace(row.ConditionKey),
			Unit:           strings.TrimSpace(row.PricingUnit),
			Currency:       strings.TrimSpace(row.Currency),
			PriceDimension: strings.TrimSpace(row.PriceDimension),
		}
		// Preserve explicit tri-states from a prior migration instead of
		// flattening them back to UNKNOWN on every re-run.
		d.Batch = triStateFromColumn(row.BatchState)
		d.LongContext = triStateFromColumn(row.LongContextState)
		// Extract only dimensions the stored evidence states explicitly.
		if strings.TrimSpace(row.NormalizedPricing) != "" {
			var view ChannelOfficialPricing
			if common.UnmarshalJsonStr(row.NormalizedPricing, &view) == nil {
				if d.ServiceTier == "" {
					d.ServiceTier = strings.TrimSpace(view.ServiceTier)
				}
				if d.Unit == "" {
					d.Unit = strings.TrimSpace(view.Unit)
				}
				if d.Currency == "" {
					d.Currency = strings.TrimSpace(view.SourceCurrency)
				}
			}
		}
		// A legacy row holds a set of tiers with several price dimensions, so
		// it is identified as a MULTI set rather than mislabelled as "input".
		if d.PriceDimension == "" {
			d.PriceDimension = "MULTI"
		}
		updates = append(updates, dimensionUpdate{
			Id:                  row.Id,
			ServiceTier:         d.ServiceTier,
			ConditionKey:        d.ConditionKey,
			BatchState:          pricingStateFromBool(d.Batch),
			LongContextState:    pricingStateFromBool(d.LongContext),
			PricingUnit:         d.Unit,
			PriceDimension:      d.PriceDimension,
			PricingDimensionKey: channelPricingDimensionsKeyDigest(d),
		})
	}

	if err := db.Transaction(func(tx *gorm.DB) error {
		for _, update := range updates {
			if err := tx.Model(&ChannelModelPricing{}).Where("id = ?", update.Id).
				Updates(map[string]any{
					"service_tier":          update.ServiceTier,
					"condition_key":         update.ConditionKey,
					"batch_state":           update.BatchState,
					"long_context_state":    update.LongContextState,
					"pricing_unit":          update.PricingUnit,
					"price_dimension":       update.PriceDimension,
					"pricing_dimension_key": update.PricingDimensionKey,
				}).Error; err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return fmt.Errorf("backfill pricing dimensions: %w", err)
	}

	// Report full-identity duplicates but never resolve them by picking a
	// winner. They are quarantined into needs_review so no layer can silently
	// choose one of several prices.
	conflicts, err := detectChannelPricingDimensionConflicts(db)
	if err != nil {
		return fmt.Errorf("detect pricing dimension conflicts: %w", err)
	}
	if len(conflicts) > 0 {
		quarantined := int64(0)
		for _, conflict := range conflicts {
			condition := "channel_id = ? AND provider = ? AND region = ? AND deployment_id = ? AND model_name = ?" +
				" AND service_tier = ? AND condition_key = ? AND batch_state = ? AND long_context_state = ?" +
				" AND pricing_unit = ? AND price_dimension = ?"
			args := []any{
				conflict.ChannelID, conflict.Provider, conflict.Region, conflict.DeploymentID,
				conflict.ModelName, conflict.ServiceTier, conflict.ConditionKey,
				conflict.BatchState, conflict.LongContextState, conflict.PricingUnit,
				conflict.PriceDimension,
			}
			var duplicates []ChannelModelPricing
			if err := db.Where(condition, args...).Order("id ASC").Find(&duplicates).Error; err != nil {
				return fmt.Errorf("load conflicting identity: %w", err)
			}
			// Keep the oldest row's identity untouched. Every additional row
			// enters the quarantine area with a distinct, non-guessable
			// condition key so the unique index can be created without
			// deleting or overwriting any price evidence.
			for i, duplicate := range duplicates {
				if i == 0 {
					continue
				}
				d := channelPricingRowDimensions(duplicate)
				d.ConditionKey = fmt.Sprintf("MIGRATION_QUARANTINE_%d", duplicate.Id)
				updates := map[string]any{
					"condition_key":         d.ConditionKey,
					"pricing_dimension_key": channelPricingDimensionsKeyDigest(d),
					"pricing_status":        ChannelPricingStatusNeedsReview,
				}
				if err := db.Model(&ChannelModelPricing{}).Where("id = ?", duplicate.Id).
					Updates(updates).Error; err != nil {
					return fmt.Errorf("quarantine conflicting identity row: %w", err)
				}
				quarantined++
			}
		}
		common.SysLog(fmt.Sprintf(
			"channel pricing dimension migration found %d conflicting identities, quarantined %d rows into needs_review",
			len(conflicts), quarantined))
	}

	// Recreate the identity index with the stable dimension digest. AutoMigrate
	// does not rebuild an existing index whose definition changed, so the old
	// index must be dropped here before the new one is created.
	if migrator.HasIndex(&ChannelModelPricing{}, channelPricingIdentityIndex) {
		if err := migrator.DropIndex(&ChannelModelPricing{}, channelPricingIdentityIndex); err != nil {
			return fmt.Errorf("drop legacy pricing identity index: %w", err)
		}
	}
	if err := migrator.CreateIndex(&ChannelModelPricing{}, channelPricingIdentityIndex); err != nil {
		return fmt.Errorf("create pricing identity index: %w", err)
	}
	// Step 14: re-run the full identity duplicate check after the index exists.
	remaining, err := detectChannelPricingDimensionConflicts(db)
	if err != nil {
		return fmt.Errorf("recheck pricing identity conflicts: %w", err)
	}
	if len(remaining) > 0 {
		return fmt.Errorf("pricing identity migration left %d unresolved duplicate identities", len(remaining))
	}
	return nil
}
