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

import "errors"

// 第 13.3 节：账号真实性验证必须分层，不能合并为一个成功标志。
//
// 五个阶段严格单调，禁止跳级：
//
//	AUTHENTICATED → ACCOUNT_IDENTIFIED → MODEL_ACCESSIBLE → PRICE_ACCESSIBLE → PRICE_CONFIRMED
//
// 只有到达 PRICE_CONFIRMED 的价格才允许标记为已验证。HTTP 200 + JSON 可解析
// 只说明"请求完成"，不足以推进任何阶段：账号身份、模型权限、价格读取权限、
// 价格有效性必须各自有独立证据。
type UpstreamAccountStage string

const (
	UpstreamStageUnauthenticated   UpstreamAccountStage = "UNAUTHENTICATED"
	UpstreamStageAuthenticated     UpstreamAccountStage = "AUTHENTICATED"
	UpstreamStageAccountIdentified UpstreamAccountStage = "ACCOUNT_IDENTIFIED"
	UpstreamStageModelAccessible   UpstreamAccountStage = "MODEL_ACCESSIBLE"
	UpstreamStagePriceAccessible   UpstreamAccountStage = "PRICE_ACCESSIBLE"
	UpstreamStagePriceConfirmed    UpstreamAccountStage = "PRICE_CONFIRMED"
)

var upstreamStageRank = map[UpstreamAccountStage]int{
	UpstreamStageUnauthenticated:   0,
	UpstreamStageAuthenticated:     1,
	UpstreamStageAccountIdentified: 2,
	UpstreamStageModelAccessible:   3,
	UpstreamStagePriceAccessible:   4,
	UpstreamStagePriceConfirmed:    5,
}

// UpstreamAccountVerificationResult 是一次账号验证的分层结论。
// Stage 是已确证的最高阶段；Reason 记录未通过或降级的确切原因。
// IdentityTrusted=false 表示上游未提供稳定账号 ID，证据必须降级为待验证。
type UpstreamAccountVerificationResult struct {
	Stage           UpstreamAccountStage `json:"stage"`
	AccountID       string               `json:"account_id,omitempty"`
	Fingerprint     string               `json:"fingerprint,omitempty"`
	IdentityTrusted bool                 `json:"identity_trusted"`
	HTTPStatus      int                  `json:"http_status,omitempty"`
	Reason          string               `json:"reason,omitempty"`
}

var (
	ErrVerificationStageRegress = errors.New("verification stage must not regress")
	ErrVerificationStageSkip    = errors.New("verification stage must advance one step at a time")
	ErrVerificationUnknownStage = errors.New("unknown verification stage")
	ErrPriceNotConfirmed        = errors.New("price is not confirmed for this account")
	ErrIdentityNotTrusted       = errors.New("upstream account identity is not trusted")
)

// RankOfStage 返回阶段序号；未知阶段返回 -1（fail-closed）。
func RankOfStage(stage UpstreamAccountStage) int {
	rank, ok := upstreamStageRank[stage]
	if !ok {
		return -1
	}
	return rank
}

// CanAdvanceVerificationStage 判断 from → to 是否合法。
// 只允许停留或前进一步；跳级、回退、未知阶段一律拒绝。
func CanAdvanceVerificationStage(from, to UpstreamAccountStage) error {
	fromRank, toRank := RankOfStage(from), RankOfStage(to)
	if fromRank < 0 || toRank < 0 {
		return ErrVerificationUnknownStage
	}
	if toRank < fromRank {
		return ErrVerificationStageRegress
	}
	if toRank-fromRank > 1 {
		return ErrVerificationStageSkip
	}
	return nil
}

// CanPublishPrice 回答该验证结果是否允许发布"已验证采购价格"。
// 仅 PRICE_CONFIRMED 且身份可信时返回 true，其余一律 fail-closed。
func (r UpstreamAccountVerificationResult) CanPublishPrice() bool {
	return r.Stage == UpstreamStagePriceConfirmed && r.IdentityTrusted
}

// RequireConfirmedPrice 是发布前的统一门禁，返回无法发布的具体原因。
func RequireConfirmedPrice(r UpstreamAccountVerificationResult) error {
	if !r.IdentityTrusted {
		return ErrIdentityNotTrusted
	}
	if r.Stage != UpstreamStagePriceConfirmed {
		return ErrPriceNotConfirmed
	}
	return nil
}

// UpstreamFetchOutcome 是上游价格接口调用的机器可读结论，用于替代
// "HTTP 200 即成功"的错误判据。
type UpstreamFetchOutcome string

const (
	UpstreamFetchOK           UpstreamFetchOutcome = "OK"           // 真实成功
	UpstreamFetchErrorObject  UpstreamFetchOutcome = "ERROR_OBJECT" // 200 但返回错误对象
	UpstreamFetchUnauthorized UpstreamFetchOutcome = "UNAUTHORIZED" // 401
	UpstreamFetchForbidden    UpstreamFetchOutcome = "FORBIDDEN"    // 403
	UpstreamFetchRateLimited  UpstreamFetchOutcome = "RATE_LIMITED" // 429，按策略退避
	UpstreamFetchServerError  UpstreamFetchOutcome = "SERVER_ERROR" // 5xx
	UpstreamFetchTimeout      UpstreamFetchOutcome = "TIMEOUT"      // 超时，不得覆盖有效价格
	UpstreamFetchInvalid      UpstreamFetchOutcome = "INVALID"      // 非法响应
)

// ClassifyUpstreamFetch 把 HTTP 状态与响应语义映射为统一结论。
// hasErrorObject 表示响应体是上游错误对象（即使 HTTP 200）。
// 超时用 httpStatus=0 + timeout=true 表示。
func ClassifyUpstreamFetch(httpStatus int, hasErrorObject bool, timeout bool) UpstreamFetchOutcome {
	if timeout || httpStatus == 0 {
		return UpstreamFetchTimeout
	}
	if hasErrorObject {
		return UpstreamFetchErrorObject
	}
	switch {
	case httpStatus == 401:
		return UpstreamFetchUnauthorized
	case httpStatus == 403:
		return UpstreamFetchForbidden
	case httpStatus == 429:
		return UpstreamFetchRateLimited
	case httpStatus >= 500 && httpStatus < 600:
		return UpstreamFetchServerError
	case httpStatus >= 200 && httpStatus < 300:
		return UpstreamFetchOK
	default:
		return UpstreamFetchInvalid
	}
}

// FetchOutcomeAllowsPublish 回答该接口结论是否允许进入价格确认阶段。
// 只有 OK 允许；限流、超时、5xx 等只能触发退避或拒绝，绝不覆盖有效价格。
func FetchOutcomeAllowsPublish(outcome UpstreamFetchOutcome) bool {
	return outcome == UpstreamFetchOK
}
