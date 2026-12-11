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
*/
package service

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"

	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// ErrPricingSyncIdentityStale means a sync task finished after the channel's
// authorization identity changed (key rotation, billing-group change, endpoint
// change or a newer task already committed). The stale task MUST NOT write its
// price rows: doing so would bill the current authorization at an old quote.
var ErrPricingSyncIdentityStale = errors.New("pricing sync identity is stale")

// PricingSyncIdentity is the unambiguous identity of one upstream sync. Every
// dimension that changes the meaning of a price is captured, so two syncs that
// differ in any of them can never be confused with each other.
type PricingSyncIdentity struct {
	ChannelID              int    `json:"channel_id"`
	Provider               string `json:"provider"`
	EndpointIdentity       string `json:"endpoint_identity"`
	CredentialFingerprint  string `json:"credential_fingerprint"`
	BillingGroup           string `json:"billing_group"`
	AuthorizationVersion   string `json:"authorization_version"`
	CatalogVersion         string `json:"catalog_version"`
	PricingSnapshotVersion string `json:"pricing_snapshot_version"`
	PricingVersion         string `json:"pricing_version"`
	VerifiedAt             int64  `json:"verified_at"`
}

// AuthorizationScope is the immutable snapshot taken when a sync task STARTS.
// It carries both the authorization inputs and the price version that was
// active at that instant. Before committing, the task re-derives the live
// authorization and compares the stored version; any mismatch makes it stale.
type AuthorizationScope struct {
	ChannelID             int    `json:"channel_id"`
	Provider              string `json:"provider"`
	EndpointIdentity      string `json:"endpoint_identity"`
	CredentialFingerprint string `json:"credential_fingerprint"`
	BillingGroup          string `json:"billing_group"`
	AuthorizationVersion  string `json:"authorization_version"`
	// BaseVersion is the active PricingVersion at task start ("" if none).
	// It is the compare operand of the commit CAS.
	BaseVersion string `json:"base_version"`
	StartedAt   int64  `json:"started_at"`
}

const channelPricingIdentityKeyPrefix = model.ChannelPricingIdentityOptionPrefix

func channelPricingIdentityKey(channelID int) string {
	return fmt.Sprintf("%s%d", channelPricingIdentityKeyPrefix, channelID)
}

// syncIdentityDigest returns a lowercase hex digest of the joined parts. Parts
// are delimited with NUL to avoid collisions between adjacent values. The name
// is deliberately distinct from the Bailian helper's sha256Hex.
func syncIdentityDigest(parts ...string) string {
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return hex.EncodeToString(sum[:])
}

// sortedKeyFingerprints derives an order-independent fingerprint of the full
// key set. Two channels that route over the same keys in a different order
// share an authorization identity; adding, removing or rotating a key changes
// it. The raw key value is never retained.
func sortedKeyFingerprints(keys []string) string {
	fingerprints := make([]string, 0, len(keys))
	for _, key := range keys {
		if fp := strings.TrimSpace(key); fp != "" {
			fingerprints = append(fingerprints, uterAPIKeyFingerprint(fp))
		}
	}
	sort.Strings(fingerprints)
	return strings.Join(fingerprints, ",")
}

// BeginPricingSync snapshots the live authorization inputs plus the currently
// active price version. It is a pure read and never writes state back. Call it
// once at the top of a sync task, before any network work.
func BeginPricingSync(
	channelID int,
	provider string,
	endpoint string,
	keys []string,
	billingGroup string,
	startedAt int64,
) AuthorizationScope {
	endpointIdentity := syncIdentityDigest(strings.ToLower(strings.TrimSpace(endpoint)))
	credentialFingerprint := sortedKeyFingerprints(keys)
	group := strings.TrimSpace(billingGroup)
	scope := AuthorizationScope{
		ChannelID:             channelID,
		Provider:              strings.TrimSpace(provider),
		EndpointIdentity:      endpointIdentity,
		CredentialFingerprint: credentialFingerprint,
		BillingGroup:          group,
		StartedAt:             startedAt,
	}
	scope.AuthorizationVersion = syncIdentityDigest(
		scope.Provider, scope.EndpointIdentity, scope.CredentialFingerprint, scope.BillingGroup,
	)
	if active := LoadChannelPricingIdentity(channelID); active != nil {
		scope.BaseVersion = active.PricingVersion
	}
	return scope
}

// authorizationScopeMatches reports whether the captured scope and a freshly
// derived live scope are identical on every authorization dimension.
func authorizationScopeMatches(a, b AuthorizationScope) bool {
	return a.ChannelID == b.ChannelID &&
		a.Provider == b.Provider &&
		a.EndpointIdentity == b.EndpointIdentity &&
		a.CredentialFingerprint == b.CredentialFingerprint &&
		a.BillingGroup == b.BillingGroup &&
		a.AuthorizationVersion == b.AuthorizationVersion
}

// AssertPricingIdentityCurrent is the pre-write guard of a sync task. It
// re-derives the live authorization from the channel's current keys, group and
// endpoint and rejects the task when they no longer match the snapshot taken
// at task start, or when a newer price version was already committed. Callers
// MUST invoke it after all upstream fetching and before any billable write.
func AssertPricingIdentityCurrent(
	channelID int,
	provider string,
	endpoint string,
	keys []string,
	billingGroup string,
	start AuthorizationScope,
) error {
	live := BeginPricingSync(channelID, provider, endpoint, keys, billingGroup, start.StartedAt)
	if !authorizationScopeMatches(start, live) {
		return fmt.Errorf("%w: channel %d authorization changed from %s to %s",
			ErrPricingSyncIdentityStale, channelID, start.AuthorizationVersion, live.AuthorizationVersion)
	}
	if current := LoadChannelPricingIdentity(channelID); current != nil {
		// String-version CAS: a task may only write on top of the exact version
		// it started from. This cannot be defeated by same-second timestamps.
		if current.PricingVersion != start.BaseVersion {
			return fmt.Errorf("%w: channel %d version moved from %s to %s",
				ErrPricingSyncIdentityStale, channelID, start.BaseVersion, current.PricingVersion)
		}
	}
	return nil
}

// LoadChannelPricingIdentity returns the durable identity of the last
// successfully committed price version, or nil if none was ever recorded.
//
// The database row is the SINGLE authoritative source. The CAS base captured
// by BeginPricingSync and the CAS compare performed inside
// CommitPricingSyncWithIdentityAndOptions (which reads through the
// transaction's connection) MUST read the same data. Reading the in-memory
// option map here while the commit reads the DB allowed a stale map entry —
// after a DB restore, a channel id recycled across databases, or a value
// published by another node — to be treated as the active base. A legitimate
// first commit was then rejected as "version moved from <stale> to <empty>",
// silently leaving the channel disabled with no prices.
//
// Every commit writes the identity to the DB inside the SAME transaction as
// the price rows, so the DB is always current. The in-memory map is a
// downstream cache published after commit and is never read back into the CAS
// protocol.
func LoadChannelPricingIdentity(channelID int) *PricingSyncIdentity {
	if channelID <= 0 || model.DB == nil {
		return nil
	}
	key := channelPricingIdentityKey(channelID)
	raw := strings.TrimSpace(readOptionInTx(model.DB, key))
	if raw == "" {
		return nil
	}
	var identity PricingSyncIdentity
	if err := common.Unmarshal([]byte(raw), &identity); err != nil {
		return nil
	}
	return &identity
}

// BuildPricingSyncIdentity derives the full version identity of a prepared
// candidate. The caller passes the scope captured at start unchanged; the
// catalog and price versions come from the prepared rows, so any price change
// produces a distinct version.
func BuildPricingSyncIdentity(
	scope AuthorizationScope,
	catalogModels []string,
	recordDigests []string,
	verifiedAt int64,
) PricingSyncIdentity {
	models := append([]string(nil), catalogModels...)
	for i := range models {
		models[i] = strings.TrimSpace(models[i])
	}
	sort.Strings(models)
	digests := append([]string(nil), recordDigests...)
	sort.Strings(digests)
	identity := PricingSyncIdentity{
		ChannelID:              scope.ChannelID,
		Provider:               scope.Provider,
		EndpointIdentity:       scope.EndpointIdentity,
		CredentialFingerprint:  scope.CredentialFingerprint,
		BillingGroup:           scope.BillingGroup,
		AuthorizationVersion:   scope.AuthorizationVersion,
		CatalogVersion:         syncIdentityDigest(models...),
		PricingSnapshotVersion: syncIdentityDigest(digests...),
		VerifiedAt:             verifiedAt,
	}
	identity.PricingVersion = syncIdentityDigest(
		identity.AuthorizationVersion, identity.CatalogVersion, identity.PricingSnapshotVersion,
	)
	return identity
}

// recordDigest builds the digest input of one prepared price row. Only fields
// that affect billing participate, so two byte-identical quotes produce the
// same snapshot version and an idempotent retry is a no-op.
func recordDigest(record model.ChannelOfficialPricingRecord) string {
	// ConditionKey carries the upstream settlement group for Uter-Router. Two
	// groups of the same model are distinct billable identities even when the
	// catalogue version is identical, so they must produce distinct digests.
	return syncIdentityDigest(
		record.ModelName, record.Provider, strings.TrimSpace(record.ConditionKey),
		record.NormalizedPricing, record.InternalPricing,
	)
}

// CommitPricingSyncWithIdentity is the compare-and-swap commit of a sync task.
// It must be called from inside the same lock that serializes syncs for the
// channel, immediately before the price rows are written, with a transaction
// that ALSO contains the price write. commitPriceRows must not commit on its
// own; it runs inside tx.
//
// The CAS rejects the task if either:
//   - the live authorization (key set / billing group / endpoint) no longer
//     matches the snapshot taken at task start, or
//   - another task committed a different price version after this task began.
//
// On success it records the new identity inside the same transaction, so the
// version guard and the price rows become visible atomically.
func CommitPricingSyncWithIdentity(
	tx *gorm.DB,
	scope AuthorizationScope,
	liveEndpoint string,
	liveKeys []string,
	liveBillingGroup string,
	catalogModels []string,
	recordDigests []string,
	verifiedAt int64,
	commitPriceRows func(*gorm.DB) error,
) (PricingSyncIdentity, error) {
	return CommitPricingSyncWithIdentityAndOptions(
		tx, scope, liveEndpoint, liveKeys, liveBillingGroup,
		catalogModels, recordDigests, verifiedAt, nil, commitPriceRows,
	)
}

// CommitPricingSyncWithIdentityAndOptions additionally writes the supplied
// option rows inside the same transaction — used to atomically switch the
// upstream billing group together with the price rows it produced and the
// identity version that authorizes them.
func CommitPricingSyncWithIdentityAndOptions(
	tx *gorm.DB,
	scope AuthorizationScope,
	liveEndpoint string,
	liveKeys []string,
	liveBillingGroup string,
	catalogModels []string,
	recordDigests []string,
	verifiedAt int64,
	extraOptions map[string]string,
	commitPriceRows func(*gorm.DB) error,
) (PricingSyncIdentity, error) {
	if tx == nil {
		return PricingSyncIdentity{}, errors.New("pricing sync commit requires a transaction")
	}
	live := BeginPricingSync(
		scope.ChannelID, scope.Provider, liveEndpoint, liveKeys, liveBillingGroup, scope.StartedAt,
	)
	if !authorizationScopeMatches(scope, live) {
		return PricingSyncIdentity{}, fmt.Errorf("%w: channel %d authorization changed from %s to %s",
			ErrPricingSyncIdentityStale, scope.ChannelID, scope.AuthorizationVersion, live.AuthorizationVersion)
	}
	// Read the current version through the transaction's connection so the
	// compare and the write share one snapshot and one lock.
	var stored PricingSyncIdentity
	currentRaw := strings.TrimSpace(readOptionInTx(tx, channelPricingIdentityKey(scope.ChannelID)))
	if currentRaw != "" {
		if err := common.Unmarshal([]byte(currentRaw), &stored); err != nil {
			return PricingSyncIdentity{}, fmt.Errorf("decode stored pricing identity: %w", err)
		}
	}
	if stored.PricingVersion != scope.BaseVersion {
		return PricingSyncIdentity{}, fmt.Errorf("%w: channel %d version moved from %s to %s",
			ErrPricingSyncIdentityStale, scope.ChannelID, scope.BaseVersion, stored.PricingVersion)
	}
	identity := BuildPricingSyncIdentity(scope, catalogModels, recordDigests, verifiedAt)
	if commitPriceRows != nil {
		if err := commitPriceRows(tx); err != nil {
			return PricingSyncIdentity{}, err
		}
	}
	if err := model.UpdateOptionInTx(tx, channelPricingIdentityKey(scope.ChannelID), string(mustMarshalIdentity(identity))); err != nil {
		return PricingSyncIdentity{}, fmt.Errorf("persist pricing sync identity: %w", err)
	}
	extraKeys := make([]string, 0, len(extraOptions))
	for key := range extraOptions {
		extraKeys = append(extraKeys, key)
	}
	sort.Strings(extraKeys)
	for _, key := range extraKeys {
		if err := model.UpdateOptionInTx(tx, key, extraOptions[key]); err != nil {
			return PricingSyncIdentity{}, fmt.Errorf("persist coupled option %s: %w", key, err)
		}
	}
	return identity, nil
}

// readOptionInTx reads an option value using the transaction's connection.
// The model package owns the table name; this mirrors its option row shape.
func readOptionInTx(tx *gorm.DB, key string) string {
	var row struct {
		Value string
	}
	err := tx.Model(&model.Option{}).Select("value").Where("key = ?", key).Limit(1).Scan(&row).Error
	if err != nil {
		return ""
	}
	return row.Value
}

func mustMarshalIdentity(identity PricingSyncIdentity) []byte {
	raw, err := common.Marshal(identity)
	if err != nil {
		// common.Marshal of a plain struct of scalars cannot fail; keep the
		// function total rather than letting a commit path panic.
		return []byte("{}")
	}
	return raw
}
