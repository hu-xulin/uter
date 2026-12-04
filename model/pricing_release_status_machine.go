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
	"errors"
	"fmt"
	"sync"
)

// PricingReleaseStatus 是价格发布的统一流程状态（第 18 章 §18.2）。
//
// 它不是第二套账本：现有 PricingRelease.Status（STAGED/ACTIVE/SUPERSEDED/
// ROLLED_BACK/FAILED）与 PricingVersionState 的 durable CAS 仍是唯一持久化
// 真源。本类型只描述"流程阶段"，通过 MapLegacyPricingReleaseStatus 与账本
// 状态双向映射，供发布资格检查、审批绑定与门禁复用，禁止绕过账本 CAS 直接
// 把流程状态写进数据库。
type PricingReleaseStatus string

const (
	PricingDraft            PricingReleaseStatus = "DRAFT"
	PricingValidating       PricingReleaseStatus = "VALIDATING"
	PricingValidationFailed PricingReleaseStatus = "VALIDATION_FAILED"
	PricingPendingApproval  PricingReleaseStatus = "PENDING_APPROVAL"
	PricingApproved         PricingReleaseStatus = "APPROVED"
	PricingPublishing       PricingReleaseStatus = "PUBLISHING"
	PricingPublished        PricingReleaseStatus = "PUBLISHED"
	PricingSuperseded       PricingReleaseStatus = "SUPERSEDED"
	PricingBlocked          PricingReleaseStatus = "BLOCKED"
	PricingRollbackPending  PricingReleaseStatus = "ROLLBACK_PENDING"
	PricingRolledBack       PricingReleaseStatus = "ROLLED_BACK"
)

var (
	ErrEmptyPricingReleaseStatus       = errors.New("pricing release status is empty")
	ErrUnknownPricingReleaseStatus     = errors.New("unknown pricing release status")
	ErrIllegalPricingReleaseTransition = errors.New("illegal pricing release status transition")
	ErrPricingReleaseVersionNotFound   = errors.New("pricing release version not found")
)

// pricingReleaseTransitions 是唯一合法状态转换表（§18.2.2）。
// 任何未列出的转换（含自环）一律拒绝，防止 DRAFT -> PUBLISHED 等越级发布。
var pricingReleaseTransitions = map[PricingReleaseStatus]map[PricingReleaseStatus]bool{
	PricingDraft: {
		PricingValidating: true,
	},
	PricingValidating: {
		PricingValidationFailed: true,
		PricingPendingApproval:  true,
		PricingBlocked:          true,
	},
	PricingPendingApproval: {
		PricingApproved: true,
		PricingBlocked:  true,
	},
	PricingApproved: {
		PricingPublishing: true,
		PricingBlocked:    true,
	},
	PricingPublishing: {
		PricingPublished: true,
		PricingBlocked:   true,
	},
	PricingPublished: {
		PricingSuperseded:      true,
		PricingRollbackPending: true,
		PricingBlocked:         true,
	},
	PricingRollbackPending: {
		PricingRolledBack: true,
		PricingBlocked:    true,
	},
}

// knownPricingReleaseStatuses 判定给定状态是否属于本状态机的合法枚举。
// 终态（VALIDATION_FAILED/PUBLISHED 的后续等）虽无出边仍是合法状态。
func knownPricingReleaseStatuses(s PricingReleaseStatus) bool {
	switch s {
	case PricingDraft, PricingValidating, PricingValidationFailed,
		PricingPendingApproval, PricingApproved, PricingPublishing,
		PricingPublished, PricingSuperseded, PricingBlocked,
		PricingRollbackPending, PricingRolledBack:
		return true
	default:
		return false
	}
}

// CanTransitionPricingRelease 判断 from -> to 是否为合法状态转换。
// 未知状态、空状态、自环、越级转换一律 false（fail-closed）。
func CanTransitionPricingRelease(from, to PricingReleaseStatus) bool {
	if !knownPricingReleaseStatuses(from) || !knownPricingReleaseStatuses(to) {
		return false
	}
	return pricingReleaseTransitions[from][to]
}

// ValidatePricingReleaseTransition 在 CanTransition 之上区分失败原因，
// 供发布入口返回明确错误码（§18.3.4 第 3 项）。
func ValidatePricingReleaseTransition(from, to PricingReleaseStatus) error {
	if from == "" || to == "" {
		return ErrEmptyPricingReleaseStatus
	}
	if !knownPricingReleaseStatuses(from) || !knownPricingReleaseStatuses(to) {
		return fmt.Errorf("%w: from=%q to=%q", ErrUnknownPricingReleaseStatus, from, to)
	}
	if !CanTransitionPricingRelease(from, to) {
		return fmt.Errorf("%w: %s -> %s", ErrIllegalPricingReleaseTransition, from, to)
	}
	return nil
}

// MapLegacyPricingReleaseStatus 把账本状态映射到统一流程状态。
//
// STAGED 是"已准备但未生效"，在流程语义上处于审批完成待发布阶段；
// 若账本标记 PublishResult=FAILED，则降级为 VALIDATION_FAILED。
// 空/未知账本状态映射到空状态，由校验函数 fail-closed，禁止猜测为可发布态。
func MapLegacyPricingReleaseStatus(legacyStatus, publishResult string) PricingReleaseStatus {
	switch legacyStatus {
	case PricingReleaseStatusStaged:
		if publishResult == "FAILED" {
			return PricingValidationFailed
		}
		return PricingApproved
	case PricingReleaseStatusActive:
		return PricingPublished
	case PricingReleaseStatusSuperseded:
		return PricingSuperseded
	case PricingReleaseStatusRolledBack:
		return PricingRolledBack
	case PricingReleaseStatusFailed:
		return PricingValidationFailed
	default:
		return ""
	}
}

// PricingReleaseTransitionGuard 在状态机上叠加并发安全的单版本转换应用器。
// 状态机函数是纯函数，本 guard 保证同一版本在同一时刻只有一个转换能成功，
// 使"重复发布""并发两管理员同时发布"在应用层也 fail-closed（§18.2.4 / §18.6.4）。
type PricingReleaseTransitionGuard struct {
	mu       sync.Mutex
	versions map[string]PricingReleaseStatus
}

// NewPricingReleaseTransitionGuard 以版本初始状态构造 guard。
func NewPricingReleaseTransitionGuard(initial map[string]PricingReleaseStatus) *PricingReleaseTransitionGuard {
	versions := make(map[string]PricingReleaseStatus, len(initial))
	for id, status := range initial {
		versions[id] = status
	}
	return &PricingReleaseTransitionGuard{versions: versions}
}

// Transition 原子地尝试把 versionID 从当前状态转换到 to。
// 版本不存在、当前状态未知、转换非法均返回错误且不改变状态。
func (g *PricingReleaseTransitionGuard) Transition(versionID string, to PricingReleaseStatus) error {
	if g == nil {
		return ErrPricingReleaseVersionNotFound
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	from, ok := g.versions[versionID]
	if !ok {
		return fmt.Errorf("%w: %s", ErrPricingReleaseVersionNotFound, versionID)
	}
	if err := ValidatePricingReleaseTransition(from, to); err != nil {
		return err
	}
	g.versions[versionID] = to
	return nil
}

// Current 读取版本当前状态。
func (g *PricingReleaseTransitionGuard) Current(versionID string) (PricingReleaseStatus, bool) {
	if g == nil {
		return "", false
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	status, ok := g.versions[versionID]
	return status, ok
}
