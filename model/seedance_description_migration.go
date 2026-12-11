/*
Copyright (C) 2023-2026 Uter.ai

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero AGPL as published by the Free Software
Foundation, either version 3 of the License, or (at your option) any later
version.
*/

package model

import (
	"fmt"
	"strings"

	"github.com/uter-ai/uter/common"

	"gorm.io/gorm"
)

// migrateSeedanceDescriptions 为渠道私有的 seedance 短名模型回填内置描述。
//
// 这些模型（seedance-2.0 / 2.5 / fast / mini / ab 变体）由渠道侧以短名售卖，
// 官方目录与上游 llm-metadata 都不认识它们，描述补全链路在没有 LLM 配置时
// 也无法生成，导致定价卡片长期显示「暂无描述。」（见历史审计快照）。
//
// 迁移严格限定在「确定为空」的范围，遵循与 migrateModelIcons 相同的原则：
//   - 只处理内置描述表里的模型名，绝不碰其它模型；
//   - description 为空才写中文单字段；
//   - descriptions 里某个语种为空才补该语种，已有译文原样保留；
//   - id + updated_time 乐观锁：回填期间管理员若编辑过该行就跳过，不覆盖。
//
// 幂等：收敛后 description 与全部语种都非空，下次启动不再命中。
func migrateSeedanceDescriptions(db *gorm.DB) error {
	if db == nil || len(seedanceBuiltinDescriptions) == 0 {
		return nil
	}

	names := make([]string, 0, len(seedanceBuiltinDescriptions))
	for name := range seedanceBuiltinDescriptions {
		names = append(names, name)
	}

	var rows []Model
	if err := db.Unscoped().
		Where("deleted_at IS NULL").
		Where("model_name IN ?", names).
		Select("id", "model_name", "description", "descriptions", "updated_time").
		Find(&rows).Error; err != nil {
		return fmt.Errorf("scan seedance models for description backfill: %w", err)
	}
	if len(rows) == 0 {
		return nil
	}

	type pending struct {
		id           int
		name         string
		description  string
		descriptions LocalizedDescription
		version      int64
		changed      bool
	}
	updates := make([]pending, 0, len(rows))
	for _, row := range rows {
		builtin := BuiltinDescriptionForModel(row.ModelName)
		if len(builtin) == 0 {
			continue
		}

		item := pending{
			id:           row.Id,
			name:         row.ModelName,
			description:  strings.TrimSpace(row.Description),
			descriptions: make(LocalizedDescription, len(row.Descriptions)+len(builtin)),
			version:      row.UpdatedTime,
		}
		for locale, text := range row.Descriptions {
			item.descriptions[locale] = text
		}

		// 单字段为空时用中文原文兜底（与 detectDescriptionLocale 的口径一致，
		// 内置描述表已带 zh 文案）。
		if item.description == "" {
			if zh := strings.TrimSpace(builtin.Resolve("zh")); zh != "" {
				item.description = zh
				item.changed = true
			}
		}
		// 逐语种只补空白，绝不覆盖已有译文。
		for locale, text := range builtin {
			if strings.TrimSpace(item.descriptions[locale]) == "" && strings.TrimSpace(text) != "" {
				item.descriptions[locale] = text
				item.changed = true
			}
		}
		if !item.changed {
			continue
		}
		updates = append(updates, item)
	}
	if len(updates) == 0 {
		return nil
	}

	filled := 0
	// 直接在传入的 db 上开事务，与 migrateModelIcons 一致：不依赖全局 DB，
	// 单测可以用带表前缀的内存库隔离，生产传入的就是全局 DB。
	err := db.Transaction(func(tx *gorm.DB) error {
		for _, item := range updates {
			encoded, err := item.descriptions.Value()
			if err != nil {
				return fmt.Errorf("encode descriptions for %q: %w", item.name, err)
			}
			// 乐观锁：回填期间运营改过这一行（updated_time 变化）就跳过，
			// 下一轮补全链路会按「只补空白」语义再次收敛。
			res := tx.Model(&Model{}).
				Where("id = ? AND updated_time = ?", item.id, item.version).
				Updates(map[string]any{
					"description":  item.description,
					"descriptions": encoded,
				})
			if res.Error != nil {
				return fmt.Errorf("backfill description for %q: %w", item.name, res.Error)
			}
			filled += int(res.RowsAffected)
		}
		return nil
	})
	if err != nil {
		return err
	}
	if filled > 0 {
		common.SysLog(common.LogText("seedance description backfill: filled %d of %d model(s)", filled, len(rows)))
	}
	return nil
}
