package service

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/constant"
	"github.com/uter-ai/uter/model"
)

// supplierInvoiceFingerprint derives the stable identity of one supplier
// document. It binds provider, channel, period, currency, source and a hash of
// the RAW rows (before any FX conversion). It deliberately excludes the
// database auto-increment id and the FX rate: re-importing the same file with a
// re-supplied rate is the SAME invoice and must not book money twice.
func supplierInvoiceFingerprint(provider string, channelID int, req UpstreamInvoiceImportRequest, rawRows []UpstreamBillingSample) string {
	// 只有显式启用额度美元归一化时才改变身份；未启用的历史账单保持原指纹，
	// 避免一次配置升级把老发票误判成新账单而重复入账。
	creditMarker := ""
	if req.CreditUSDToRealUSD {
		creditMarker = "|credit_usd_to_real_usd"
	}
	material := fmt.Sprintf("%s|%d|%s|%s|%s|%s|%s|%s%s",
		provider, channelID,
		strings.ToUpper(strings.TrimSpace(req.Currency)),
		strings.TrimSpace(req.Period),
		strings.TrimSpace(req.SupplierAccount),
		strings.TrimSpace(req.InvoiceNumber),
		strings.TrimSpace(req.Source),
		hashRawInvoiceRows(rawRows),
		creditMarker,
	)
	sum := sha256.Sum256([]byte(material))
	return hex.EncodeToString(sum[:])
}

// hashRawInvoiceRows hashes the canonical encoding of the rows as supplied,
// before any mutation. JSON encoding of a fixed struct field order is stable.
func hashRawInvoiceRows(rows []UpstreamBillingSample) string {
	encoded, err := common.Marshal(rows)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(encoded)
	return hex.EncodeToString(sum[:])
}

// UpstreamInvoiceImportRequest is one supplier invoice import. Rows carry the
// supplier's own currency; FXRate converts them to USD. A non-USD invoice
// without a rate is rejected instead of being stored as if it were USD.
type UpstreamInvoiceImportRequest struct {
	Period   string  `json:"period"`
	Currency string  `json:"currency"`
	FXRate   float64 `json:"fx_rate,omitempty"`
	// FXRateDecimal is the exact rate for new imports. When both it and the
	// legacy FXRate are supplied they must agree after normalization, otherwise
	// the import is rejected rather than silently choosing one.
	FXRateDecimal   string `json:"fx_rate_decimal,omitempty"`
	Source          string `json:"source"`
	Note            string `json:"note"`
	SupplierAccount string `json:"supplier_account,omitempty"`
	InvoiceNumber   string `json:"invoice_number,omitempty"`
	// CostVerificationAuthorized / BalanceDeltaUSD 只在操作员已取得真实账户
	// 余额与账单授权后填写。它们是成本验证证据，不参与发票身份指纹。
	CostVerificationAuthorized bool    `json:"cost_verification_authorized,omitempty"`
	BalanceDeltaUSD            float64 `json:"balance_delta_usd,omitempty"`
	// CreditUSDToRealUSD marks rows whose OriginalCostDecimal/UpstreamCostUSD
	// are credit dollars (¥1 到账 $1 面值), not real USD. The importer resolves
	// the provider from the channel and converts with that provider's
	// 充值成本率 ÷ USDExchangeRate before reconciliation. Invalid rate or an
	// unrecognized channel fails closed.
	CreditUSDToRealUSD bool                    `json:"credit_usd_to_real_usd,omitempty"`
	Rows               []UpstreamBillingSample `json:"rows"`
}

// creditUSDProviderForChannel resolves the provider whose recharge cost rate
// must normalize an explicitly supplied credit-dollar invoice. Uter-API and
// Uter Route share the conversion formula but not the cost basis: xxapi.ai is
// 1.0304 while Dreamrouter is 6.886. Keeping the identity in one place stops
// an explicit invoice from silently booking a 6.68x wrong cost.
func creditUSDProviderForChannel(channel *model.Channel) string {
	if channel == nil {
		return ""
	}
	// Channel type wins over host so a branded 65 channel can never be
	// mistaken for the subscription provider by a stale Base URL.
	if channel.Type == constant.ChannelTypeUterRoute {
		return "uterroute"
	}
	if channel.Type == constant.ChannelTypeUterClaude {
		return "uterclaude"
	}
	if channel.Type == constant.ChannelTypeUterGPT {
		return "utergpt"
	}
	if channel.Type == constant.ChannelTypeUterAPI {
		return "uterapi"
	}
	if IsUterRouteHost(channel.GetBaseURL()) {
		return "uterroute"
	}
	base := strings.ToLower(strings.TrimSpace(channel.GetBaseURL()))
	if strings.Contains(base, "xxapi.ai") || IsUterAPIHost(channel.GetBaseURL()) {
		return "uterapi"
	}
	return ""
}

// isUterAPICreditUSDChannel keeps the account-authority verifier scoped to the
// Uter-API/xxapi.ai account. Uter Route credits settle without those operator
// account credentials, so broadening this predicate would make the verifier
// fail against the wrong provider.
func isUterAPICreditUSDChannel(channel *model.Channel) bool {
	return creditUSDProviderForChannel(channel) == "uterapi"
}

// UpstreamInvoiceRow keeps the supplier usage next to Uter's computed charge so
// the imported invoice can be re-audited without re-running the request.
type UpstreamInvoiceRow struct {
	UpstreamBillingSample
	Status        string  `json:"status"`
	UterCostUSD   float64 `json:"uter_cost_usd"`
	DifferenceUSD float64 `json:"difference_usd"`
	DifferencePct float64 `json:"difference_pct"`
	Reason        string  `json:"reason,omitempty"`
}

// UpstreamInvoiceImportResult is the stored invoice plus the reconciliation
// detail returned to the operator.
type UpstreamInvoiceImportResult struct {
	Invoice          model.UpstreamBillingInvoice `json:"invoice"`
	Rows             []UpstreamInvoiceRow         `json:"rows"`
	Summary          map[string]int               `json:"summary"`
	CostVerification CostVerificationResult       `json:"cost_verification"`
}

// rowsFromStoredInvoice rebuilds the audit rows of a previously imported
// invoice so an idempotent re-import returns the same evidence, not an empty
// result.
func rowsFromStoredInvoice(invoice *model.UpstreamBillingInvoice) []UpstreamInvoiceRow {
	var rows []UpstreamInvoiceRow
	if invoice == nil || invoice.Rows == "" {
		return rows
	}
	_ = common.UnmarshalJsonStr(invoice.Rows, &rows)
	return rows
}

// ImportUpstreamBillingInvoice validates, reconciles and persists one supplier
// invoice. It never changes any sale or purchase price.
func ImportUpstreamBillingInvoice(channel *model.Channel, req UpstreamInvoiceImportRequest) (UpstreamInvoiceImportResult, error) {
	var result UpstreamInvoiceImportResult
	if channel == nil {
		return result, errors.New("channel is required")
	}
	if len(req.Rows) == 0 {
		return result, errors.New("invoice has no rows")
	}
	if len(req.Rows) > 5000 {
		return result, errors.New("invoice has too many rows (maximum 5000)")
	}
	for i := range req.Rows {
		row := &req.Rows[i]
		row.ModelName = strings.TrimSpace(row.ModelName)
		if row.ModelName == "" {
			return result, errors.New("invoice row model name is required")
		}
		if math.IsNaN(row.UpstreamCostUSD) || math.IsInf(row.UpstreamCostUSD, 0) || row.UpstreamCostUSD < 0 {
			return result, errors.New("invoice row cost must be a finite non-negative number")
		}
		for _, value := range []float64{
			row.InputTokens, row.OutputTokens, row.CacheReadTokens,
			row.CacheCreationTokens, row.DurationSeconds,
		} {
			if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 {
				return result, errors.New("invoice usage must be finite and non-negative")
			}
		}
		if row.ImageCount < 0 {
			return result, errors.New("invoice image count must be non-negative")
		}
	}

	// Immutable pre-FX copy: the identity hash must not change when the caller
	// re-supplies a rate on a re-import of the same document. req.Rows is a
	// slice sharing the caller's backing array, so all post-fingerprint FX
	// mutations go into workingRows, never back into req.Rows — otherwise a
	// re-import would hash already-converted rows and create a duplicate.
	rawRows := append([]UpstreamBillingSample(nil), req.Rows...)
	workingRows := append([]UpstreamBillingSample(nil), req.Rows...)

	// 额度美元面值与 Uter 冻结的真实美元成本必须先归一，否则同一请求会被
	// 误判为显著成本差异。成本率按渠道 provider 读取：Uter-API/xxapi.ai
	// 与 Uter Route/Dreamrouter 不得共用 1.0304。原始行仍保留在 rawRows 中
	// 参与幂等指纹，历史发票指纹不受影响。
	if req.CreditUSDToRealUSD {
		provider := creditUSDProviderForChannel(channel)
		if provider == "" {
			return result, errors.New("credit_usd_to_real_usd is only allowed for Uter-API/xxapi.ai or Uter Route/Dreamrouter channels")
		}
		factor, factorErr := currentUterAPICreditUSDToRealUSDFactorForProvider(provider)
		if factorErr != nil {
			return result, factorErr
		}
		for i := range workingRows {
			row := &workingRows[i]
			amount, parseErr := decimal.NewFromString(strings.TrimSpace(row.OriginalCostDecimal))
			if strings.TrimSpace(row.OriginalCostDecimal) == "" {
				amount = decimal.NewFromFloat(row.UpstreamCostUSD)
				parseErr = nil
			}
			if parseErr != nil {
				return result, fmt.Errorf("invoice row %d original amount is invalid: %w", i, parseErr)
			}
			real := amount.Mul(factor)
			row.OriginalCostDecimal = real.String()
			row.UpstreamCostDecimal = real.String()
			row.UpstreamCostUSD, _ = real.Float64()
			if math.IsNaN(row.UpstreamCostUSD) || math.IsInf(row.UpstreamCostUSD, 0) {
				return result, fmt.Errorf("invoice row %d normalized amount overflows", i)
			}
		}
	}

	currency := strings.ToUpper(strings.TrimSpace(req.Currency))
	if currency == "" {
		currency = "USD"
	}

	// 精确汇率解析：新请求优先 FXRateDecimal；新旧字段同时存在时必须归一化
	// 后一致，否则拒绝导入（不能静默选一个）。解析走 Decimal 入口，旧接口仅
	// 为兼容调用方保留。
	explicitRateStr := strings.TrimSpace(req.FXRateDecimal)
	if explicitRateStr != "" && req.FXRate > 0 {
		legacyRate, _ := decimal.NewFromFloat(req.FXRate).Float64()
		exactRate, parseErr := decimal.NewFromString(explicitRateStr)
		if parseErr != nil {
			return result, fmt.Errorf("invalid fx_rate_decimal: %w", parseErr)
		}
		legacyDecimal := decimal.NewFromFloat(legacyRate)
		if !exactRate.Equal(legacyDecimal) {
			return result, fmt.Errorf("fx_rate(%v) and fx_rate_decimal(%s) disagree; refusing import", req.FXRate, explicitRateStr)
		}
	}
	if explicitRateStr == "" && req.FXRate > 0 {
		explicitRateStr = strconv.FormatFloat(req.FXRate, 'f', -1, 64)
	}
	fxSourceLabel := "invoice_import"
	if strings.TrimSpace(req.Source) != "" {
		fxSourceLabel = "invoice_import:" + strings.TrimSpace(req.Source)
	}
	resolved, resolveErr := ResolveExchangeRateToUSDDecimal(currency, explicitRateStr, fxSourceLabel, time.Now().Unix())
	if resolveErr != nil {
		return result, resolveErr
	}
	fxRate, _ := resolved.Rate.Float64()
	fxSource, fxVersion := resolved.Source, resolved.Version

	// 导入方提供的非 USD 汇率写入历史表（精确字段为真源），后续同币种账单
	// 可复用同一口径。已在上面的 Decimal 入口校验方向、正数与来源。
	if currency != "USD" && explicitRateStr != "" {
		if saveErr := model.SaveBillingExchangeRateDecimal(
			currency, "USD", resolved.EffectiveAt, resolved.Rate, model.FXSourceOperator,
		); saveErr != nil {
			common.SysError(common.LogText("save invoice exchange rate failed: %v", saveErr))
		}
	}
	provider := UpstreamProviderForChannel(channel.Type, channel.GetBaseURL()).ID
	fingerprint := supplierInvoiceFingerprint(provider, channel.Id, req, rawRows)
	if existing, lookupErr := model.GetUpstreamBillingInvoiceByFingerprint(channel.Id, fingerprint); lookupErr != nil {
		return result, lookupErr
	} else if existing != nil {
		// Same supplier document imported again: return the original, never
		// book a second ledger entry.
		result.Invoice = *existing
		result.Rows = rowsFromStoredInvoice(existing)
		result.Summary = map[string]int{"DUPLICATE": 1}
		return result, nil
	}

	// 精确金额路径：每行先取原始金额（优先 Decimal 字段），用同一汇率快照
	// 换算，原始与 USD 金额分别留痕。累计全部用 Decimal，5000 行也不会漂移。
	originalTotalDecimal := decimal.Zero
	for i := range workingRows {
		row := &workingRows[i]
		var original decimal.Decimal
		if strings.TrimSpace(row.OriginalCostDecimal) != "" {
			amount, err := decimal.NewFromString(strings.TrimSpace(row.OriginalCostDecimal))
			if err != nil {
				return result, fmt.Errorf("invoice row %d original amount is invalid: %w", i, err)
			}
			if amount.IsNegative() {
				return result, fmt.Errorf("invoice row %d amount cannot be negative", i)
			}
			original = amount
		} else {
			// 兼容历史请求：原始金额在 UpstreamCostUSD，立即转 Decimal，避免
			// 后续累计再经 float64。
			if math.IsNaN(row.UpstreamCostUSD) || math.IsInf(row.UpstreamCostUSD, 0) {
				return result, fmt.Errorf("invoice row %d cost is not finite", i)
			}
			original = decimal.NewFromFloat(row.UpstreamCostUSD)
		}
		converted := original.Mul(resolved.Rate)
		row.OriginalCostDecimal = original.String()
		row.UpstreamCostDecimal = converted.String()
		originalTotalDecimal = originalTotalDecimal.Add(original)
		// 对账函数仍读 float64 字段；写回换算后的 USD 供其使用。
		row.UpstreamCostUSD, _ = converted.Float64()
		if math.IsNaN(row.UpstreamCostUSD) || math.IsInf(row.UpstreamCostUSD, 0) {
			return result, errors.New("invoice row cost overflows after conversion")
		}
	}
	originalTotal, _ := originalTotalDecimal.Float64()

	report, err := ReconcileUpstreamBillingSamples(channel, workingRows)
	if err != nil {
		return result, err
	}
	rows := make([]UpstreamInvoiceRow, 0, len(report.Results))
	totalUpstreamDecimal := decimal.Zero
	totalUterDecimal := decimal.Zero
	counts := map[string]int{}
	for i, item := range report.Results {
		sample := workingRows[i]
		rows = append(rows, UpstreamInvoiceRow{
			UpstreamBillingSample: sample,
			Status:                item.Status,
			UterCostUSD:           item.UterCostUSD,
			DifferenceUSD:         item.DifferenceUSD,
			DifferencePct:         item.DifferencePct,
			Reason:                item.Reason,
		})
		// 明细汇总用 Decimal：直接读每行的 UpstreamCostDecimal，而不是先转
		// float64 再相加。Uter 侧成本已是独立的 Money 精确链路。
		if strings.TrimSpace(sample.UpstreamCostDecimal) != "" {
			amount, parseErr := decimal.NewFromString(sample.UpstreamCostDecimal)
			if parseErr != nil {
				return result, fmt.Errorf("invoice row %d converted amount is invalid: %w", i, parseErr)
			}
			totalUpstreamDecimal = totalUpstreamDecimal.Add(amount)
		} else {
			totalUpstreamDecimal = totalUpstreamDecimal.Add(decimal.NewFromFloat(sample.UpstreamCostUSD))
		}
		totalUterDecimal = totalUterDecimal.Add(decimal.NewFromFloat(item.UterCostUSD))
		counts[item.Status]++
	}
	totalUpstream, _ := totalUpstreamDecimal.Float64()
	totalUter, _ := totalUterDecimal.Float64()
	encoded, err := common.Marshal(rows)
	if err != nil {
		return result, err
	}
	fingerprintValue := fingerprint
	invoice := model.UpstreamBillingInvoice{
		ChannelId: channel.Id, Provider: provider, Fingerprint: &fingerprintValue,
		Period: strings.TrimSpace(req.Period), Currency: currency, FXRate: fxRate,
		FXSource: fxSource, FXVersion: fxVersion,
		FXRateDecimal:           resolved.Rate.String(),
		OriginalTotalDecimal:    originalTotalDecimal.String(),
		TotalUpstreamUSDDecimal: totalUpstreamDecimal.String(),
		TotalUterUSDDecimal:     totalUterDecimal.String(),
		OriginalTotal:           originalTotal, TotalUpstreamUSD: totalUpstream,
		TotalUterUSD:               totalUter,
		SupplierAccount:            strings.TrimSpace(req.SupplierAccount),
		InvoiceNumber:              strings.TrimSpace(req.InvoiceNumber),
		CostVerificationAuthorized: req.CostVerificationAuthorized,
		BalanceDeltaUSD:            req.BalanceDeltaUSD,
		Source:                     strings.TrimSpace(req.Source), Note: strings.TrimSpace(req.Note),
		Matched: counts[UpstreamSampleMatched], Mismatched: counts[UpstreamSampleMismatched],
		Unmatched:   counts[UpstreamSampleNoPrice] + counts[UpstreamSampleNoRequest] + counts[UpstreamSampleNoCost],
		Unsupported: counts[UpstreamSampleUnsupported],
		Rows:        string(encoded),
	}
	originalMoney, _ := model.MoneyFromString(originalTotalDecimal.String())
	upstreamMoney, _ := model.MoneyFromString(totalUpstreamDecimal.String())
	ledgerEntry := model.BillingFinancialLedger{
		EntryKey:       "supplier_invoice|" + fingerprint,
		EntryType:      model.BillingLedgerEntrySupplierInvoice,
		ChannelId:      channel.Id,
		OriginalAmount: originalMoney, Currency: currency, FXRate: fxRate,
		FXRateDecimal: resolved.Rate.String(), FXSource: fxSource,
		FXVersion: fxVersion, FXEffectiveAt: resolved.EffectiveAt,
		AmountUSD: upstreamMoney,
		Status:    model.BillingLedgerStatusRecorded,
		Source:    invoice.Source, Reference: fingerprint,
	}
	// Invoice + ledger are one atomic unit. A ledger failure rolls back the
	// invoice and is returned to the caller; it is never downgraded to a log.
	if err := model.SaveUpstreamBillingInvoiceWithLedger(&invoice, ledgerEntry); err != nil {
		common.SysError(common.LogText("supplier invoice import failed atomically: channel=%d: %s", channel.Id, err.Error()))
		return result, err
	}
	result.Invoice = invoice
	result.Rows = rows
	result.Summary = counts
	result.CostVerification = verifyImportedInvoiceCost(channel, req, rows, totalUter, totalUpstream)
	return result, nil
}

// verifyImportedInvoiceCost 把真实账单导入结果接上 §4.6 成本验证引擎。
// 余额变化必须由服务端凭据登录真实上游、读取真实用量账本独立推导；推导失败
// 即 BLOCKED/UNVERIFIED，不得采信请求体金额，也不得用账单金额自身充当余额变化。
func verifyImportedInvoiceCost(
	channel *model.Channel,
	req UpstreamInvoiceImportRequest,
	rows []UpstreamInvoiceRow,
	theoreticalUSD, billUSD float64,
) CostVerificationResult {
	// 请求体里的 CostVerificationAuthorized / SupplierAccount / BalanceDeltaUSD
	// 只作为操作员填报的审计证据保留，不参与授权判定。服务端必须用自身持有的
	// 订阅账户凭据登录真实上游、读取用量账本，才能授予成本验证权限。
	systemUsage := invoiceSystemUsageFromSnapshots(rows)
	var billUsage float64
	for i := range rows {
		sample := rows[i].UpstreamBillingSample
		billUsage += sample.InputTokens + sample.OutputTokens + sample.CacheReadTokens +
			sample.CacheCreationTokens + sample.DurationSeconds + float64(sample.ImageCount)
	}
	authority := serverUpstreamAccountAuthority(channel.Id, upstreamInvoiceAuthorityIDs(rows))
	engine := ChannelCostVerificationEngine{}
	if !authority.HasAuthority {
		return engine.Verify(CostVerificationInput{})
	}
	verified := engine.Verify(CostVerificationInput{
		HasAuthority:       true,
		TheoreticalCostUSD: decimal.NewFromFloat(theoreticalUSD).String(),
		BillAmountUSD:      decimal.NewFromFloat(billUSD).String(),
		BalanceDeltaUSD:    authority.BalanceDeltaUSD.String(),
		SystemUsage:        decimal.NewFromFloat(systemUsage).String(),
		BillUsage:          decimal.NewFromFloat(billUsage).String(),
		Tolerance:          decimal.NewFromFloat(0.05),
	})
	verified.AuthorityEvidence = authority.Evidence
	verified.BalanceDeltaUSD = authority.BalanceDeltaUSD.String()
	verified.VerifiedAt = authority.VerifiedAt
	return verified
}

// upstreamInvoiceAuthorityIDs collects the exact request/billing identities a
// server-side account check must prove. A row without any identity cannot be
// tied to the real ledger, so it never contributes to authorization.
func upstreamInvoiceAuthorityIDs(rows []UpstreamInvoiceRow) []string {
	ids := make([]string, 0, len(rows))
	for i := range rows {
		id := strings.TrimSpace(rows[i].RequestId)
		if id == "" {
			id = strings.TrimSpace(rows[i].BillingLineId)
		}
		ids = append(ids, id)
	}
	return upstreamAuthorityRequestIDs(ids)
}

// supplierInvoiceEvidenceForRequest 返回同一 request id 命中的、已通过逐维
// 对账的供应商账单行及其发票头。只有 MATCHED 行才算真实账单证据；金额相等
// 但 request id 不一致、或状态为 MISMATCHED 的行一律 fail-closed。
func supplierInvoiceEvidenceForRequest(channelID int, requestID string) (UpstreamInvoiceRow, model.UpstreamBillingInvoice, bool) {
	if model.DB == nil || channelID <= 0 || strings.TrimSpace(requestID) == "" {
		return UpstreamInvoiceRow{}, model.UpstreamBillingInvoice{}, false
	}
	invoices, err := model.ListUpstreamBillingInvoices(channelID, 100)
	if err != nil {
		return UpstreamInvoiceRow{}, model.UpstreamBillingInvoice{}, false
	}
	for _, invoice := range invoices {
		for _, row := range rowsFromStoredInvoice(&invoice) {
			if row.RequestId == requestID && row.Status == UpstreamSampleMatched {
				return row, invoice, true
			}
		}
	}
	return UpstreamInvoiceRow{}, model.UpstreamBillingInvoice{}, false
}

// costVerificationFromMonitorEvidence 把监测同一请求已冻结的价格快照、发票行
// 和服务端独立校验出的真实账户余额变化交给 §4.6 引擎做独立验证。余额必须由
// 服务端凭据登录真实上游、读取真实用量账本推导；请求体/发票头里的授权布尔和
// 金额只是审计证据，缺失服务端授权时一律 BLOCKED。
// costRows 是生产结算落库的成本行，仅作审计旁证保留在签名中，不参与 VERIFIED
// 判定——理论成本只从冻结快照独立重算，避免自我验证。
func costVerificationFromMonitorEvidence(
	requestID string,
	snapshot *model.BillingPriceSnapshot,
	costRows []model.BillingCostBreakdown,
	invoiceRow UpstreamInvoiceRow,
	invoice model.UpstreamBillingInvoice,
) CostVerificationResult {
	_ = costRows // audit-side evidence only; never a source of theoretical cost
	engine := ChannelCostVerificationEngine{}
	if snapshot == nil {
		return engine.Verify(CostVerificationInput{})
	}
	// 发票头里的授权布尔和余额来自导入请求，属于审计证据而非服务端认证。
	// 只有服务端用自身凭据登录真实上游、读到同一 request id 的账本行后才授权。
	authority := serverUpstreamAccountAuthority(invoice.ChannelId, []string{requestID})
	if !authority.HasAuthority {
		return engine.Verify(CostVerificationInput{})
	}

	// §4.6/§5.2 独立验证原则：理论采购成本必须由监测侧独立重算，绝不能读
	// 生产结算落库的成本行（costRows）——那是用同一个结算函数证明自己正确，
	// 属于自我验证。这里只从冻结快照的 price_contract/billing_expression 和
	// usage 独立推导 quota，再换算成 USD；不支持的表达式或缺失契约一律
	// 走 UNVERIFIED，绝不用共享引擎结果补位。
	// costRows 仅作为审计旁证保留在监测报告别处，不参与 VERIFIED 判定。
	independent := theoreticalQuotaDetailed(snapshot)
	theoreticalCostUSD := ""
	if independent.ok && independent.derivation == BillingDerivationIndependent && independent.quota > 0 {
		quotaPerUnit := decimal.NewFromFloat(snapshot.QuotaPerUnit)
		if snapshot.QuotaPerUnit <= 0 {
			quotaPerUnit = decimal.NewFromFloat(common.QuotaPerUnit)
		}
		cost := decimal.NewFromFloat(float64(independent.quota)).Div(quotaPerUnit)
		if cost.IsPositive() {
			theoreticalCostUSD = cost.String()
		}
	}

	semantic, _ := model.GetUsageSemanticByRequest(requestID)
	verified := engine.Verify(CostVerificationInput{
		HasAuthority:       true,
		TheoreticalCostUSD: theoreticalCostUSD,
		BillAmountUSD:      decimal.NewFromFloat(invoiceRow.UpstreamCostUSD).String(),
		BalanceDeltaUSD:    authority.BalanceDeltaUSD.String(),
		SystemUsage:        decimal.NewFromFloat(normalizedUsageTotalFromBreakdown(snapshot.UsageBreakdown, semantic)).String(),
		BillUsage:          decimal.NewFromFloat(normalizedUsageTotalFromSample(invoiceRow.UpstreamBillingSample, semantic)).String(),
		Tolerance:          decimal.NewFromFloat(0.05),
	})
	verified.AuthorityEvidence = authority.Evidence
	verified.BalanceDeltaUSD = authority.BalanceDeltaUSD.String()
	verified.VerifiedAt = authority.VerifiedAt
	return verified
}

// normalizedUsageTotalFromBreakdown 按冻结 usage 的语义归一化输入维度：
// Claude 语义的 prompt 是 base，需要显式加缓存维度；其他语义的 prompt 已含
// 缓存，再加一次会凭空膨胀用量。未知语义按较保守的 base-only 口径处理。
func normalizedUsageTotalFromBreakdown(raw string, semantic string) float64 {
	usage := map[string]any{}
	if common.UnmarshalJsonStr(raw, &usage) != nil || len(usage) == 0 {
		return 0
	}
	prompt, _ := usageAmount(usage, "prompt_tokens", "input_tokens", "text_input_tokens")
	completion, _ := usageAmount(usage, "completion_tokens", "output_tokens", "text_output_tokens")
	total := prompt + completion
	if semantic == model.UsageSemanticAnthropic {
		cacheRead, _ := usageAmount(usage, "cache_read_tokens", "cache_read_input_tokens")
		cacheCreation, _ := usageAmount(usage, "cache_creation_tokens", "cache_creation_input_tokens")
		total += cacheRead + cacheCreation
	}
	if seconds, ok := usageAmount(usage, "duration", "duration_seconds", "seconds"); ok {
		total += seconds
	}
	if images, ok := usageAmount(usage, "image_count"); ok {
		total += images
	}
	return total
}

func normalizedUsageTotalFromSample(sample UpstreamBillingSample, semantic string) float64 {
	total := sample.InputTokens + sample.OutputTokens
	if semantic == model.UsageSemanticAnthropic {
		total += sample.CacheReadTokens + sample.CacheCreationTokens
	}
	return total + sample.DurationSeconds + float64(sample.ImageCount)
}

// invoiceSystemUsageFromSnapshots 从 Uter 自己冻结的结算凭证读取用量，
// 而不是从供应商账单行复制一份来“验证”账单行。没有 request id 或凭证时
// 返回 0，使 UsageVsBill 失败并阻止 VERIFIED。
func invoiceSystemUsageFromSnapshots(rows []UpstreamInvoiceRow) float64 {
	var total float64
	for i := range rows {
		requestID := strings.TrimSpace(rows[i].RequestId)
		if requestID == "" {
			continue
		}
		snapshot, err := model.GetBillingPriceSnapshotByRequest(requestID, rows[i].ModelName)
		if err != nil || snapshot == nil {
			continue
		}
		usage := map[string]any{}
		if common.UnmarshalJsonStr(snapshot.UsageBreakdown, &usage) != nil {
			continue
		}
		for _, keys := range [][]string{
			{"prompt_tokens", "input_tokens"},
			{"completion_tokens", "output_tokens"},
			{"cache_read_tokens", "cache_read_input_tokens"},
			{"cache_creation_tokens", "cache_creation_input_tokens"},
		} {
			if value, ok := usageAmount(usage, keys...); ok {
				total += value
			}
		}
	}
	return total
}
