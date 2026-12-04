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
	"strings"

	"gorm.io/gorm"
)

// ErrPricingReleaseImmutable 表示对价格版本账本的语义改写或删除被拒绝。
//
// 根因链：PricingRelease 是发布账本，历史账单通过 release_id / 版本哈希
// 追溯当时的价格事实。在 16.1 审计前，只有 CAS 激活（改 status）这一条
// 隐式约束，没有任何机制阻止直接 UPDATE model_snapshot / pricing_data_hash
// / fx_version 等语义列——一旦被改写，历史版本就无法复现。
//
// 修复采用 GORM 回调作为源头守卫：所有 UPDATE/DELETE 路径都经过它，
// 而不是逐点给每个管理接口加 if。
var ErrPricingReleaseImmutable = errors.New("pricing release ledger is immutable after publish")

// mutablePricingReleaseColumns 是发布后唯一允许更新的生命周期列。
// 它们描述版本的"命运"（是否生效、缓存是否失效、发布是否成功），
// 不改变版本包含的价格事实本身。
var mutablePricingReleaseColumns = map[string]struct{}{
	"status":           {},
	"published_at":     {},
	"cache_status":     {},
	"publish_result":   {},
	"failure_reason":   {},
	"rolled_back_from": {},
	"updated_at":       {},
}

func isMutablePricingReleaseColumn(column string) bool {
	column = strings.ToLower(strings.TrimSpace(column))
	_, ok := mutablePricingReleaseColumns[column]
	return ok
}

// immutableReleaseFieldsOf 列出 struct 中非零的语义字段列名。
// 用于拦截 db.Save(&release) / db.Model(&release).Updates(&release) 这类
// 以结构体为载体的更新（此时 tx.Statement.Dest 是 *PricingRelease）。
func immutableReleaseFieldsOf(r *PricingRelease) []string {
	if r == nil {
		return nil
	}
	var out []string
	add := func(column, value string) {
		if value != "" {
			out = append(out, column)
		}
	}
	add("release_id", r.ReleaseID)
	if r.ChannelID != 0 {
		out = append(out, "channel_id")
	}
	if r.Version != 0 {
		out = append(out, "version")
	}
	add("task_id", r.TaskID)
	add("model_scope", r.ModelScope)
	add("model_snapshot", r.ModelSnapshot)
	add("source_versions", r.SourceVersions)
	add("rule_versions", r.RuleVersions)
	add("fx_version", r.FXVersion)
	add("model_set_hash", r.ModelSetHash)
	add("pricing_data_hash", r.PricingDataHash)
	add("diff_json", r.DiffJSON)
	add("verification_result", r.VerificationResult)
	if r.CreatedAt != 0 {
		out = append(out, "created_at")
	}
	return out
}

// BeforeUpdate 是价格版本的不可变守卫。
//
// map 更新：只检查被更新的列名，因此 ActivatePricingRelease 的 status /
// published_at 更新和 cache_status 更新都照常放行；任何语义列更新被拒绝。
// struct 更新：检查载体中所有非零语义字段，拒绝 Save 一个读回的版本。
//
// 注意：守卫不依赖行的当前状态——没有任何合法路径会在 UPDATE 中写语义列，
// 语义列只在 Create 时一次性写入。因此账本内所有版本（含 STAGED/FAILED）
// 的语义字段都不可变，比施工单"发布后不可变"更严格，但不破坏任何现有路径。
func (r *PricingRelease) BeforeUpdate(tx *gorm.DB) error {
	if tx == nil || tx.Statement == nil {
		return nil
	}
	switch dest := tx.Statement.Dest.(type) {
	case map[string]interface{}:
		for column := range dest {
			if !isMutablePricingReleaseColumn(column) {
				return fmt.Errorf("%w: update column %s", ErrPricingReleaseImmutable, column)
			}
		}
	case *PricingRelease:
		for _, column := range immutableReleaseFieldsOf(dest) {
			return fmt.Errorf("%w: update column %s", ErrPricingReleaseImmutable, column)
		}
	case []PricingRelease:
		for i := range dest {
			for _, column := range immutableReleaseFieldsOf(&dest[i]) {
				return fmt.Errorf("%w: update column %s", ErrPricingReleaseImmutable, column)
			}
		}
	}
	return nil
}

// BeforeDelete 禁止删除价格版本账本的任何记录。
// 发布记录、回滚记录乃至 FAILED 记录都是审计事实；删除会让 release_id
// 指向空版本，历史账单与 diff 链随之断裂。版本更替一律"新增 + 切换指针"。
func (r *PricingRelease) BeforeDelete(*gorm.DB) error {
	return fmt.Errorf("%w: delete is never allowed on the release ledger", ErrPricingReleaseImmutable)
}
