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
package service

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/model"
)

// PricingVersionStage is the recoverable commit state of one channel's price
// version. A candidate is staged outside the write transaction so SQLite never
// holds a long lock while prices are fetched, derived or verified.
type PricingVersionStage string

const (
	PricingVersionStateActive  PricingVersionStage = "ACTIVE"
	PricingVersionStateFailed  PricingVersionStage = "FAILED"
	PricingVersionStateStaged  PricingVersionStage = "STAGED"
	pricingVersionStatePrefix                      = model.UterRoutePricingVersionOptionPrefix
	pricingVersionRequiredKeys                     = "official_price,upstream_discount,channel_price,sale_price,manual_price_protection,auto_verify,price_identity,billing_expr"
)

// PricingVersionCheck is one gate that must pass before a candidate version is
// allowed to activate.
type PricingVersionCheck struct {
	Name   string `json:"name"`
	Passed bool   `json:"passed"`
	Reason string `json:"reason,omitempty"`
}

// PricingVersionCandidate is a fully prepared, not yet active price version.
type PricingVersionCandidate struct {
	ChannelID int    `json:"channel_id"`
	Version   string `json:"version"`
	// TaskID identifies the scheduler/task family recorded on the release.
	TaskID string `json:"task_id,omitempty"`
	// SourceRunID is the unique PriceUpdateRun.RunID for this exact execution.
	// It is deliberately separate from TaskID: task family names are not run IDs.
	SourceRunID string `json:"source_run_id,omitempty"`
	// BaseVersion is the active version the candidate was prepared against.
	// When non-empty, activation is a compare-and-swap: it succeeds only if the
	// durable active version is still BaseVersion at commit time. This prevents
	// a stale sync task that returns late from overwriting a newer price version.
	// Empty keeps legacy behavior for callers that do not track a base version.
	BaseVersion string                               `json:"base_version,omitempty"`
	Records     []model.ChannelOfficialPricingRecord `json:"records"`
	Checks      []PricingVersionCheck                `json:"checks"`
	PreparedAt  int64                                `json:"prepared_at"`
	// 以下字段必须代表本次实际计算所使用的输入快照，随版本一起提交并参与
	// CAS，禁止在发布时从进程内缓存回填成「看起来完整」的虚构快照。
	ModelSetHash    string            `json:"model_set_hash,omitempty"`
	PricingDataHash string            `json:"pricing_data_hash,omitempty"`
	SourceVersions  map[string]string `json:"source_versions,omitempty"`
	RuleVersions    map[string]string `json:"rule_versions,omitempty"`
	FXVersion       string            `json:"fx_version,omitempty"`
	// CatalogBinding is written inside the same activation transaction as the
	// price rows and ACTIVE state. A candidate without one (legacy direct
	// callers) simply skips the binding write.
	CatalogBinding *PricingVersionCatalogBinding `json:"catalog_binding,omitempty"`
	// ExtraOptions are option rows written inside the same activation
	// transaction. Used by the manual sync to commit a discount-group switch
	// together with the price rows and version it was derived from, so a new
	// group can never be active against old prices.
	ExtraOptions map[string]string `json:"extra_options,omitempty"`
	// IdentityCommit is an optional provider-specific authorization CAS that
	// runs INSIDE the activation transaction, before any price row is written.
	// Uter-API uses it to keep its key/endpoint/group identity atomic with the
	// price rows. It returns option values that must be published to the
	// in-memory option map only after the transaction commits. A nil hook means
	// the provider has no independent identity protocol.
	// It is deliberately excluded from JSON: hooks are process-local code.
	IdentityCommit func(tx *gorm.DB) (map[string]string, error) `json:"-"`
	// RolledBackFrom marks a rollback activation and is written to the release
	// ledger's rolled_back_from column. Empty for a normal publish.
	RolledBackFrom string `json:"rolled_back_from,omitempty"`
	// ForceRewrite bypasses the version/fingerprint idempotency short-circuit.
	// Creation and post-edit re-verification derive a fresh sale price that may
	// have been cleared from the stored rows; skipping the write would leave
	// the channel stuck at official-only even though the upstream version is
	// unchanged. Periodic refreshes leave it false and stay idempotent.
	ForceRewrite bool `json:"force_rewrite,omitempty"`
}

// pricingVersionBindingWriteHook is a test-only failure injection point. It
// runs inside the activation transaction, immediately before the catalogue
// binding is written, so a test can prove a binding failure rolls back the
// price rows and the ACTIVE state together. Production always leaves it nil.
var pricingVersionBindingWriteHook func() error

// ErrPricingVersionConflict signals that the durable active version changed
// after this candidate was prepared (a concurrent sync committed a newer one).
var ErrPricingVersionConflict = errors.New("pricing version conflict: active version changed since prepare")

// durableActiveVersion reads the committed active version from the option table
// inside the caller's transaction. Unlike LoadPricingVersionState (which reads
// the in-memory OptionMap), this observes other tasks' committed writes, so it
// is the correct source of truth for a compare-and-swap.
func durableActiveVersion(tx *gorm.DB, channelID int) (string, error) {
	version, _, err := durableActiveVersionAndFingerprint(tx, channelID)
	return version, err
}

// durableActiveVersionAndFingerprint additionally returns the content
// fingerprint of the rows the active version was last committed with. A state
// written before the fingerprint existed returns an empty string, which forces
// one rewrite so a derivation-code fix can self-heal rows whose upstream
// version never changed.
func durableActiveVersionAndFingerprint(tx *gorm.DB, channelID int) (string, string, error) {
	state, err := durableActivePricingState(tx, channelID)
	if err != nil || state == nil {
		return "", "", err
	}
	return state.ActiveVersion, state.ContentFingerprint, nil
}

// durableActivePricingState 读取事务内可见的完整 ACTIVE 状态，
// 供双重 CAS 与内容指纹比对使用。
func durableActivePricingState(tx *gorm.DB, channelID int) (*PricingVersionState, error) {
	var option model.Option
	err := tx.Where("key = ?", pricingVersionStateKey(channelID)).First(&option).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var state PricingVersionState
	if err := common.Unmarshal([]byte(strings.TrimSpace(option.Value)), &state); err != nil {
		return nil, err
	}
	if state.Status != PricingVersionStateActive {
		return nil, nil
	}
	return &state, nil
}

// PricingVersionState is the durable, recoverable commit record for a channel.
type PricingVersionState struct {
	ChannelID     int                 `json:"channel_id"`
	Status        PricingVersionStage `json:"status"`
	ActiveVersion string              `json:"active_version,omitempty"`
	// ContentFingerprint is the hash of the derived price rows committed with
	// ActiveVersion. The upstream version alone cannot prove the rows are
	// current: derivation code can change while the upstream catalogue version
	// stays identical.
	ContentFingerprint string `json:"content_fingerprint,omitempty"`
	// 以下字段是双重 CAS 的第二重身份：模型集合摘要与完整价格数据摘要。
	// 旧状态没有这些字段时按兼容路径处理，并在下一次发布补齐。
	ModelSetHash    string `json:"model_set_hash,omitempty"`
	PricingDataHash string `json:"pricing_data_hash,omitempty"`
	FXVersion       string `json:"fx_version,omitempty"`
	Candidate       string `json:"candidate,omitempty"`
	LastError       string `json:"last_error,omitempty"`
	UpdatedAt       int64  `json:"updated_at"`
}

func pricingVersionStateKey(channelID int) string {
	return fmt.Sprintf("%s%d", pricingVersionStatePrefix, channelID)
}

// LoadPricingVersionState returns the persisted commit state, or nil when the
// channel has never gone through a versioned commit.
func LoadPricingVersionState(channelID int) *PricingVersionState {
	if channelID <= 0 {
		return nil
	}
	raw := strings.TrimSpace(common.GetOption(pricingVersionStateKey(channelID)))
	if raw == "" {
		return nil
	}
	var state PricingVersionState
	if err := common.Unmarshal([]byte(raw), &state); err != nil {
		return nil
	}
	return &state
}

func stateString(state PricingVersionState) string {
	raw, err := common.Marshal(state)
	if err != nil {
		return ""
	}
	return string(raw)
}

func savePricingVersionState(tx *gorm.DB, state PricingVersionState) error {
	raw, err := common.Marshal(state)
	if err != nil {
		return err
	}
	if tx != nil {
		return model.UpdateOptionInTx(tx, pricingVersionStateKey(state.ChannelID), string(raw))
	}
	return model.UpdateOption(pricingVersionStateKey(state.ChannelID), string(raw))
}

// requiredPricingVersionChecks is the ordered list of gates the caller must
// prove before activation. All nine steps from the pricing contract are
// represented: official price, upstream discount, channel price, sale price,
// manual protection, auto verification, price identity, expression compile,
// and version generation (the last is computed here).
func requiredPricingVersionChecks() []string {
	return strings.Split(pricingVersionRequiredKeys, ",")
}

// pricingVersionRowEvidence distinguishes a usable price contract from an
// official absolute tier. Upstream expressions and ratio-only references are
// legitimate quote contracts but must never be promoted into Tiers; requiring
// Tiers on every row would reject those rows and violate the four-class price
// rule. Review-only rows are parked for an operator: they may defer the
// upstream/channel quote, but sale_price still refuses to make them billable.
type pricingVersionRowEvidence struct {
	official     bool
	upstream     bool
	channel      bool
	saleContract bool
}

func pricingVersionRowContract(view model.ChannelOfficialPricing, internalRaw string) pricingVersionRowEvidence {
	hasOfficialTier := len(view.Tiers) > 0
	hasRatioBasis := view.RatioBasis != nil
	hasExecutableExpr := strings.TrimSpace(view.BillingExpr) != "" &&
		view.ExpressionStatus == UpstreamExpressionExecutable
	hasChannelQuote := view.ChannelPrice != nil ||
		len(view.ChannelPriceTiers) > 0 || view.DiscountRatio != nil

	saleContractOK := false
	if strings.TrimSpace(internalRaw) != "" {
		var internal model.ChannelInternalPricing
		if common.UnmarshalJsonStr(internalRaw, &internal) == nil {
			if _, err := model.NormalizeChannelInternalPricing(&internal); err == nil {
				saleContractOK = true
			}
		}
	}

	// A sale-price expression is a separate contract. It must never satisfy
	// the upstream-discount or channel-quote gates; otherwise an operator sale
	// price can masquerade as upstream purchase evidence when ChannelPrice is
	// missing. Review-only rows may defer these gates but remain non-billable.
	return pricingVersionRowEvidence{
		// A review-only row is a parsed, explicitly non-billable contract,
		// not an invented price. It must satisfy the structural gate so the
		// version can persist the review marker; the sale-price gate stays
		// closed because no executable price is derived for that row.
		official:     hasOfficialTier || hasRatioBasis || hasExecutableExpr || hasChannelQuote || view.NeedsReview,
		upstream:     hasChannelQuote || hasRatioBasis || hasExecutableExpr || view.NeedsReview,
		channel:      hasChannelQuote || hasExecutableExpr || view.NeedsReview,
		saleContract: saleContractOK,
	}
}

// candidateVersionID derives a deterministic version from the prepared rows.
func candidateVersionID(records []model.ChannelOfficialPricingRecord) string {
	parts := make([]string, 0, len(records))
	for _, record := range records {
		parts = append(parts, strings.Join([]string{
			record.Provider, record.ModelProvider, record.ModelName,
			record.Currency, record.NormalizedPricing, record.InternalPricing,
			record.PurchasePricing,
		}, "|"))
	}
	sort.Strings(parts)
	digest := sha256.Sum256([]byte(strings.Join(parts, "\n")))
	return fmt.Sprintf("%x", digest[:16])
}

// PricingFingerprintInput 是价格版本内容指纹的完整输入。
// 指纹必须覆盖价格值、价格语义维度和所有影响派生售价的输入版本，
// 不能只覆盖上游目录版本或价格数字。
type PricingFingerprintInput struct {
	ChannelID      int
	ModelSet       []string
	Records        []model.ChannelOfficialPricingRecord
	SourceVersions map[string]string
	RuleVersions   map[string]string
	FXVersion      string
}

// normalizedPricingFingerprint 用切片代替 map，保证序列化顺序稳定；
// common.Marshal 底层是通用 JSON 编码器，不承诺 map 键顺序，
// 因此指纹输入必须先转成按 key 排序的键值切片。
type normalizedPricingFingerprint struct {
	ChannelID      int                                  `json:"channel_id"`
	ModelSet       []string                             `json:"model_set"`
	Records        []model.ChannelOfficialPricingRecord `json:"records"`
	SourceVersions []string                             `json:"source_versions,omitempty"`
	RuleVersions   []string                             `json:"rule_versions,omitempty"`
	FXVersion      string                               `json:"fx_version,omitempty"`
}

func sortedVersionEntries(versions map[string]string) []string {
	if len(versions) == 0 {
		return nil
	}
	keys := make([]string, 0, len(versions))
	for key := range versions {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	entries := make([]string, 0, len(keys))
	for _, key := range keys {
		entries = append(entries, key+"="+versions[key])
	}
	return entries
}

// NormalizePricingFingerprintInput 把指纹输入规范为确定性顺序，并拒绝空
// 模型集合或空价格记录集。规范化直接修改传入结构，调用方应传副本。
func NormalizePricingFingerprintInput(input *PricingFingerprintInput) error {
	if input == nil {
		return errors.New("pricing fingerprint input is required")
	}
	if input.ChannelID <= 0 {
		return errors.New("channel id is required")
	}
	for i := range input.ModelSet {
		input.ModelSet[i] = strings.TrimSpace(input.ModelSet[i])
	}
	sort.Strings(input.ModelSet)
	input.ModelSet = slices.Compact(input.ModelSet)
	if len(input.ModelSet) == 0 {
		return errors.New("model set must not be empty")
	}
	if len(input.Records) == 0 {
		return errors.New("pricing records must not be empty")
	}
	sort.SliceStable(input.Records, func(i, j int) bool {
		return model.CanonicalPricingIdentityKey(input.Records[i]) <
			model.CanonicalPricingIdentityKey(input.Records[j])
	})
	return nil
}

// CalculatePricingFingerprint 使用项目现有 JSON 编码与 SHA-256 计算指纹。
func CalculatePricingFingerprint(value any) (string, error) {
	raw, err := common.Marshal(value)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

// buildPricingFingerprints 返回规范化后的模型集合摘要与完整价格数据摘要。
// 两者都基于输入副本，绝不改变候选自身的记录顺序。
func buildPricingFingerprints(input PricingFingerprintInput) (string, string, error) {
	normalized := input
	normalized.ModelSet = append([]string(nil), input.ModelSet...)
	normalized.Records = append([]model.ChannelOfficialPricingRecord(nil), input.Records...)
	if err := NormalizePricingFingerprintInput(&normalized); err != nil {
		return "", "", err
	}
	modelSetHash, err := CalculatePricingFingerprint(normalized.ModelSet)
	if err != nil {
		return "", "", err
	}
	dataHash, err := CalculatePricingFingerprint(normalizedPricingFingerprint{
		ChannelID:      normalized.ChannelID,
		ModelSet:       normalized.ModelSet,
		Records:        normalized.Records,
		SourceVersions: sortedVersionEntries(normalized.SourceVersions),
		RuleVersions:   sortedVersionEntries(normalized.RuleVersions),
		FXVersion:      normalized.FXVersion,
	})
	if err != nil {
		return "", "", err
	}
	return modelSetHash, dataHash, nil
}

// pricingFingerprintInputForCandidate 从候选构造完整输入。候选未提供快照时
// 从发布前的真实输入源补齐，并在发布账本标记回退来源，禁止伪装成候选提供。
func pricingFingerprintInputForCandidate(candidate *PricingVersionCandidate) PricingFingerprintInput {
	modelSet := make([]string, 0, len(candidate.Records))
	for _, record := range candidate.Records {
		if name := strings.TrimSpace(record.ModelName); name != "" {
			modelSet = append(modelSet, name)
		}
	}
	sourceVersions := candidate.SourceVersions
	if len(sourceVersions) == 0 && candidate.CatalogBinding != nil {
		sourceVersions = map[string]string{
			"catalog": strings.TrimSpace(candidate.CatalogBinding.CatalogVersion),
		}
	}
	snapshot := model.CurrentCacheInvalidationSnapshot()
	ruleVersions := candidate.RuleVersions
	if len(ruleVersions) == 0 {
		ruleVersions = map[string]string{
			string(model.CacheDimPricingRule):  strconv.FormatUint(snapshot.Versions[model.CacheDimPricingRule], 10),
			string(model.CacheDimModelMapping): strconv.FormatUint(snapshot.Versions[model.CacheDimModelMapping], 10),
			string(model.CacheDimExpression):   strconv.FormatUint(snapshot.Versions[model.CacheDimExpression], 10),
			string(model.CacheDimRelease):      strconv.FormatUint(snapshot.Versions[model.CacheDimRelease], 10),
		}
	}
	fxVersion := strings.TrimSpace(candidate.FXVersion)
	if fxVersion == "" {
		fxVersion = strconv.FormatUint(snapshot.Versions[model.CacheDimFX], 10)
	}
	return PricingFingerprintInput{
		ChannelID:      candidate.ChannelID,
		ModelSet:       modelSet,
		Records:        candidate.Records,
		SourceVersions: sourceVersions,
		RuleVersions:   ruleVersions,
		FXVersion:      fxVersion,
	}
}

// pricingReleaseForCandidate 把已通过门禁的价格版本转换为发布账本记录。
// 所有字段都来自候选本身或当前失效快照，不复制外部合计，保证发布记录可复算。
func pricingReleaseForCandidate(
	candidate *PricingVersionCandidate,
	version, fingerprint string,
	baseVersion int64,
	input PricingFingerprintInput,
	modelSetHash, pricingDataHash string,
) model.PricingRelease {
	modelNames := append([]string(nil), input.ModelSet...)
	scopeRaw, _ := common.Marshal(modelNames)
	snapshotRaw, _ := common.Marshal(map[string]any{
		"fingerprint":       fingerprint,
		"model_set_hash":    modelSetHash,
		"pricing_data_hash": pricingDataHash,
		"records":           candidate.Records,
		"source_versions":   sortedVersionEntries(input.SourceVersions),
		"rule_versions":     sortedVersionEntries(input.RuleVersions),
		"fx_version":        input.FXVersion,
		"snapshot_capture":  "candidate_snapshot_or_declared_fallback",
		"prepared_at":       candidate.PreparedAt,
	})
	verificationRaw, _ := common.Marshal(candidate.Checks)
	diffRaw, _ := common.Marshal(map[string]any{
		"from_version":      baseVersion,
		"to_version":        version,
		"fingerprint":       fingerprint,
		"model_set_hash":    modelSetHash,
		"pricing_data_hash": pricingDataHash,
		"models":            modelNames,
	})
	catalogRaw := ""
	if candidate.CatalogBinding != nil {
		if raw, err := common.Marshal(candidate.CatalogBinding); err == nil {
			catalogRaw = string(raw)
		}
	}
	sourceRaw, _ := common.Marshal(map[string]any{
		"catalog_binding": catalogRaw,
		"versions":        sortedVersionEntries(input.SourceVersions),
	})
	ruleVersionsRaw, _ := common.Marshal(sortedVersionEntries(input.RuleVersions))
	taskID := strings.TrimSpace(candidate.TaskID)
	if taskID == "" {
		taskID = "pricing-version"
	}
	return model.PricingRelease{
		ReleaseID:          fmt.Sprintf("release-%d-%s-%d", candidate.ChannelID, version, time.Now().UnixNano()),
		ChannelID:          candidate.ChannelID,
		Version:            baseVersion + 1,
		TaskID:             taskID,
		ModelScope:         string(scopeRaw),
		ModelSetHash:       modelSetHash,
		PricingDataHash:    pricingDataHash,
		ModelSnapshot:      model.EncodePricingSnapshot(string(snapshotRaw)),
		SourceVersions:     string(sourceRaw),
		RuleVersions:       string(ruleVersionsRaw),
		FXVersion:          input.FXVersion,
		DiffJSON:           string(diffRaw),
		VerificationResult: string(verificationRaw),
		Status:             model.PricingReleaseStatusStaged,
		PublishResult:      "SUCCESS",
		RolledBackFrom:     candidate.RolledBackFrom,
		CreatedAt:          time.Now().Unix(),
	}
}

// validatePricingVersionCandidate checks completeness and every gate.
func validatePricingVersionCandidate(candidate *PricingVersionCandidate) error {
	if candidate == nil || candidate.ChannelID <= 0 {
		return errors.New("pricing version candidate is invalid")
	}
	if len(candidate.Records) == 0 {
		return errors.New("pricing version candidate has no price rows")
	}
	passed := make(map[string]bool, len(candidate.Checks))
	for _, check := range candidate.Checks {
		if check.Passed {
			passed[check.Name] = true
		}
	}
	missing := make([]string, 0)
	for _, name := range requiredPricingVersionChecks() {
		if !passed[name] {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("incomplete pricing version: checks failed or missing: %s", strings.Join(missing, ","))
	}
	return nil
}

// ActivatePricingVersion promotes a fully prepared candidate in one short
// transaction. Preparing the candidate (all network, derivation and
// verification work) happens before this call, so the transaction only writes
// the final price rows and the durable commit state. A failure leaves the
// previously active version untouched.
func ActivatePricingVersion(candidate *PricingVersionCandidate) error {
	if err := validatePricingVersionCandidate(candidate); err != nil {
		markPricingVersionFailed(candidate, err)
		return err
	}
	version := strings.TrimSpace(candidate.Version)
	contentFingerprint := candidateVersionID(candidate.Records)
	if version == "" {
		version = contentFingerprint
	}
	// 内容指纹与基准版本构成双重 CAS 的身份。全部输入来自候选快照，
	// 在打开写事务之前完成，避免长时间持有 SQLite 写锁。
	fingerprintInput := pricingFingerprintInputForCandidate(candidate)
	modelSetHash, pricingDataHash, err := buildPricingFingerprints(fingerprintInput)
	if err != nil {
		markPricingVersionFailed(candidate, err)
		return err
	}
	candidate.ModelSetHash = modelSetHash
	candidate.PricingDataHash = pricingDataHash
	candidate.SourceVersions = fingerprintInput.SourceVersions
	candidate.RuleVersions = fingerprintInput.RuleVersions
	candidate.FXVersion = fingerprintInput.FXVersion
	// Idempotency must follow the durable active version, not the in-memory
	// option cache: a stale cache entry can make a fresh database look as if a
	// version was already committed and skip the price-row write entirely.
	activeState, err := durableActivePricingState(model.DB, candidate.ChannelID)
	if err != nil {
		return err
	}
	committed, fingerprint := "", ""
	if activeState != nil {
		committed, fingerprint = activeState.ActiveVersion, activeState.ContentFingerprint
	}
	// candidate.Version is the UPSTREAM catalogue version: a derivation-code fix
	// can change every price row while the upstream version stays identical. The
	// content fingerprint closes that gap — a stored version without a matching
	// fingerprint rewrites the rows once (an empty fingerprint from a
	// pre-upgrade state also forces exactly one self-healing rewrite).
	// 第二重身份（完整价格数据摘要）必须同时匹配，防止同一发布身份承载
	// 不同内容；旧状态缺少新字段时按兼容路径允许一次补齐。
	sameContent := activeState == nil || activeState.PricingDataHash == "" ||
		activeState.PricingDataHash == pricingDataHash
	if committed == version && fingerprint == contentFingerprint && sameContent && !candidate.ForceRewrite {
		return nil // idempotent retry of the same logical version and rows
	}
	state := PricingVersionState{
		ChannelID:          candidate.ChannelID,
		Status:             PricingVersionStateActive,
		ActiveVersion:      version,
		ContentFingerprint: contentFingerprint,
		ModelSetHash:       modelSetHash,
		PricingDataHash:    pricingDataHash,
		FXVersion:          fingerprintInput.FXVersion,
		UpdatedAt:          time.Now().Unix(),
	}
	stateRaw, err := common.Marshal(state)
	if err != nil {
		return err
	}
	// Serialize the catalogue binding BEFORE the transaction so a marshal error
	// never happens while the SQLite write lock is held.
	bindingKey, bindingRaw := "", ""
	if candidate.CatalogBinding != nil {
		bindingBytes, marshalErr := common.Marshal(candidate.CatalogBinding)
		if marshalErr != nil {
			return marshalErr
		}
		bindingRaw = string(bindingBytes)
		bindingKey = uterRouteCatalogBindingKey(candidate.ChannelID)
	}
	extraOptionKeys := make([]string, 0, len(candidate.ExtraOptions))
	for key := range candidate.ExtraOptions {
		extraOptionKeys = append(extraOptionKeys, key)
	}
	sort.Strings(extraOptionKeys)
	// 发布上下文必须与发布账本使用同一份规则版本编码。先在这里编码，
	// 失败时事务尚未开启，不会留下半成品状态。
	billingRuleVersionRaw, err := common.Marshal(sortedVersionEntries(fingerprintInput.RuleVersions))
	if err != nil {
		markPricingVersionFailed(candidate, err)
		return err
	}
	billingRuleVersion := string(billingRuleVersionRaw)
	// An identity CAS hook (Uter-API) runs inside the same transaction, before
	// any price row is written. Its option values stay local until commit, so a
	// rejected CAS rolls back both the identity and the prices together.
	var committedIdentityOptions map[string]string
	var publishedRelease model.PricingRelease
	err = model.DB.Transaction(func(tx *gorm.DB) error {
		// Compare-and-swap against the durable active version — UNCONDITIONALLY,
		// including an empty base. An empty BaseVersion means "this task was
		// prepared against a channel with no active version"; it is a claim
		// that must be verified, never a wildcard that skips the check. Without
		// this, a slow first-sync task returning after a fast one committed
		// silently overwrites the newer version and its price rows.
		base := strings.TrimSpace(candidate.BaseVersion)
		durable, err := durableActiveVersion(tx, candidate.ChannelID)
		if err != nil {
			return err
		}
		durable = strings.TrimSpace(durable)
		if durable != base {
			return fmt.Errorf("%w: base=%q durable=%q", ErrPricingVersionConflict, base, durable)
		}
		if candidate.IdentityCommit != nil {
			options, identityErr := candidate.IdentityCommit(tx)
			if identityErr != nil {
				return identityErr
			}
			committedIdentityOptions = options
		}
		// P0-2：发布账本与价格行、ACTIVE 版本同事务提交。numeric CAS 以当前
		// ACTIVE 发布号为基准；若其间出现人工改价产生的新发布，整笔回滚，
		// 旧版本继续生效，绝不出现"价格已换、发布号未换"的半套状态。
		activeReleaseVersion, err := model.CurrentActivePricingReleaseVersionInTx(tx, candidate.ChannelID)
		if err != nil {
			return err
		}
		publishedRelease = pricingReleaseForCandidate(
			candidate, version, contentFingerprint, activeReleaseVersion,
			fingerprintInput, modelSetHash, pricingDataHash,
		)
		publishedRelease.CacheStatus = "PUBLISHED"
		if err := tx.Create(&publishedRelease).Error; err != nil {
			return err
		}
		if err := model.ActivatePricingRelease(tx, publishedRelease.ReleaseID, candidate.ChannelID, activeReleaseVersion); err != nil {
			return err
		}
		// 发布账本先于价格行生成，本行价格才能冻结它真正所属的发布身份。
		// 复制记录而非改写 candidate：candidate.Records 仍是发布快照与
		// PricingDataHash 的输入，携带 release ID 会形成自引用哈希。
		releaseRecords := append([]model.ChannelOfficialPricingRecord(nil), candidate.Records...)
		for i := range releaseRecords {
			releaseRecords[i].ReleaseID = publishedRelease.ReleaseID
			releaseRecords[i].SourceRunID = strings.TrimSpace(candidate.SourceRunID)
			releaseRecords[i].FXVersion = publishedRelease.FXVersion
			releaseRecords[i].BillingRuleVersion = billingRuleVersion
		}
		if _, err := model.UpsertChannelOfficialPricingInTx(tx, releaseRecords); err != nil {
			return err
		}
		if err := model.UpdateOptionInTx(tx, pricingVersionStateKey(candidate.ChannelID), string(stateRaw)); err != nil {
			return err
		}
		if bindingKey != "" {
			if pricingVersionBindingWriteHook != nil {
				if err := pricingVersionBindingWriteHook(); err != nil {
					return err
				}
			}
			if err := model.UpdateOptionInTx(tx, bindingKey, bindingRaw); err != nil {
				return err
			}
		}
		for _, key := range extraOptionKeys {
			if err := model.UpdateOptionInTx(tx, key, candidate.ExtraOptions[key]); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		// A CAS conflict is a normal concurrency outcome, not a failure of the
		// channel's active version. Do NOT mark FAILED here: that would clear the
		// ActiveVersion and make a healthy channel look versionless. The newer
		// committed version stays active; only the stale candidate is rejected.
		if !errors.Is(err, ErrPricingVersionConflict) {
			markPricingVersionFailed(candidate, err)
		}
		return err
	}
	// Publish the committed state to memory only after the transaction succeeds.
	if err := model.ApplyOptionMapValue(pricingVersionStateKey(candidate.ChannelID), string(stateRaw)); err != nil {
		common.SysError(common.LogText("publish pricing version state: channel_id=%d error=%v",
			candidate.ChannelID, err))
	}
	if bindingKey != "" {
		if err := model.ApplyOptionMapValue(bindingKey, bindingRaw); err != nil {
			common.SysError(common.LogText("publish pricing version catalogue binding: channel_id=%d error=%v",
				candidate.ChannelID, err))
		}
	}
	for _, key := range extraOptionKeys {
		if err := model.ApplyOptionMapValue(key, candidate.ExtraOptions[key]); err != nil {
			common.SysError(common.LogText("publish pricing version extra option: channel_id=%d key=%s error=%v",
				candidate.ChannelID, key, err))
		}
	}
	for key, value := range committedIdentityOptions {
		if err := model.ApplyOptionMapValue(key, value); err != nil {
			common.SysError(common.LogText("publish pricing version identity option: channel_id=%d key=%s error=%v",
				candidate.ChannelID, key, err))
		}
	}
	// 事务已成功提交，现在才允许执行失效与跨实例通知。
	cacheStatus := "INVALIDATED"
	if invalidationErr := InvalidatePublishedPricing(PricingReleaseInvalidation{
		ChannelID: candidate.ChannelID,
		Dimensions: []model.CacheInvalidationDimension{
			model.CacheDimOfficialSource, model.CacheDimUpstreamQuote,
			model.CacheDimPurchaseCost, model.CacheDimPricingRule,
			model.CacheDimFX, model.CacheDimModelMapping,
			model.CacheDimExpression, model.CacheDimRelease,
		},
	}); invalidationErr != nil {
		cacheStatus = "INVALIDATION_PENDING"
		common.SysError(common.LogText(
			"pricing release cache invalidation pending: release_id=%s channel_id=%d error=%v",
			publishedRelease.ReleaseID, candidate.ChannelID, invalidationErr))
	}
	if model.DB != nil && publishedRelease.ReleaseID != "" {
		if err := model.DB.Model(&model.PricingRelease{}).
			Where("release_id = ?", publishedRelease.ReleaseID).
			Update("cache_status", cacheStatus).Error; err != nil {
			common.SysError(common.LogText(
				"persist pricing release cache status: release_id=%s error=%v",
				publishedRelease.ReleaseID, err))
		}
	}
	// §15.9.3：事务提交后重新读取真实生效数据并与候选指纹比对。
	// 不一致时返回错误，调用方不得把 run 标记为 COMPLETED。
	if _, verificationErr := VerifyPublishedPricingVersion(
		candidate.ChannelID, version, modelSetHash, pricingDataHash,
	); verificationErr != nil {
		return fmt.Errorf("%w: %v", ErrPublishVerificationFailed, verificationErr)
	}
	return nil
}

func markPricingVersionFailed(candidate *PricingVersionCandidate, cause error) {
	if candidate == nil || candidate.ChannelID <= 0 {
		return
	}
	// A rejected candidate is diagnostic detail, NOT a reason to clear the
	// channel's committed ACTIVE version. Preserve the durable active version
	// in the FAILED record so a healthy channel never looks versionless after a
	// transient gate/binding/database failure. CAS conflicts do not call here,
	// but other failures must obey the same invariant.
	active, fingerprint, activeErr := durableActiveVersionAndFingerprint(model.DB, candidate.ChannelID)
	if activeErr != nil {
		// The database is unreliable right now; writing a FAILED state would
		// itself risk clobbering the last known active version. Leave it alone.
		common.SysError(common.LogText("skip pricing version failure marker: channel_id=%d error=%v",
			candidate.ChannelID, activeErr))
		return
	}
	state := PricingVersionState{
		ChannelID:          candidate.ChannelID,
		Status:             PricingVersionStateFailed,
		ActiveVersion:      active,
		ContentFingerprint: fingerprint,
		Candidate:          candidate.Version,
		LastError:          cause.Error(),
		UpdatedAt:          time.Now().Unix(),
	}
	if err := savePricingVersionState(nil, state); err != nil {
		common.SysError(common.LogText("persist failed pricing version state: channel_id=%d error=%v",
			candidate.ChannelID, err))
	}
	if err := model.ApplyOptionMapValue(pricingVersionStateKey(candidate.ChannelID), stateString(state)); err != nil {
		common.SysError(common.LogText("publish failed pricing version state: channel_id=%d error=%v",
			candidate.ChannelID, err))
	}
	// Persist a FAILED release row so failed publishes are queryable with their
	// cause (§P1 §3.3). It never carries a new version and never touches the
	// ACTIVE release: the previous valid version stays intact and rollbackable.
	failedRelease := model.PricingRelease{
		ReleaseID:          fmt.Sprintf("failed-%d-%s-%d", candidate.ChannelID, candidate.Version, time.Now().UnixNano()),
		ChannelID:          candidate.ChannelID,
		Version:            -1,
		TaskID:             strings.TrimSpace(candidate.TaskID),
		ModelSnapshot:      "[]",
		VerificationResult: string(mustMarshalJSONString(candidate.Checks)),
		Status:             model.PricingReleaseStatusFailed,
		PublishResult:      "FAILED",
		FailureReason:      cause.Error(),
		CreatedAt:          time.Now().Unix(),
	}
	if err := model.DB.Create(&failedRelease).Error; err != nil {
		common.SysError(common.LogText("persist failed pricing release: channel_id=%d error=%v",
			candidate.ChannelID, err))
	}
}

// mustMarshalJSONString marshals a value to a JSON string for audit storage.
// It never fails for the plain check structs used here; on any error it stores
// an empty object rather than aborting failure accounting.
func mustMarshalJSONString(v any) string {
	raw, err := common.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(raw)
}
