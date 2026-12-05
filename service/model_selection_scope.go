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

import "sort"

// ModelScopeResult 是一次模型范围判定的完整结果。
// Missing 与 Recovered 只用于 MANUAL 模式下的可解释性，绝不触发自动扩集合。
type ModelScopeResult struct {
	Selected    []string
	Added       []string
	Missing     []string
	Recovered   []string
	RejectedIDs []string
}

// ApplyModelSelection 按第 15 章 §15.5 判定本次同步的模型范围。
//
// 真源是 ChannelAutoModelListSyncEnabled 所使用的同一 ModelListMode：
//   - FOLLOW_ALL（"upstream"）：以上游集合为准，识别新增/消失；新增模型仍需后续
//     身份与价格证据验证，本函数只给出候选范围，不自动上架。
//   - MANUAL（默认，包括未知值）：人工选择集合是绝对边界，上游新增不扩集合，
//     人工模型从上游消失标记 MISSING，恢复时标记 RECOVERED，绝不按相似名字配对。
//
// 模型以稳定 ID 匹配（map 的 key），绝不按名字强行匹配；ID 不同即视为不同模型。
func ApplyModelSelection(
	mode string,
	selectedByID map[string]string,
	upstreamByID map[string]string,
	previousUpstreamByID map[string]string,
) ModelScopeResult {
	result := ModelScopeResult{}
	if normalizeChannelModelListMode(mode) == ChannelModelListModeManual {
		ids := make([]string, 0, len(selectedByID))
		for id := range selectedByID {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		for _, id := range ids {
			if _, ok := upstreamByID[id]; !ok {
				// The upstream source model is gone: report it and prune it from
				// the effective manual selection. New upstream IDs are never added.
				result.Missing = append(result.Missing, id)
				continue
			}
			result.Selected = append(result.Selected, id)
			if _, ok := previousUpstreamByID[id]; ok {
				continue
			}
			// 上游首次出现该 ID：若此前曾缺失则视为恢复；否则是被人工选中后才出现，
			// 不纳入自动上架，仅记录候选。
			if previousUpstreamByID != nil {
				result.Recovered = append(result.Recovered, id)
			}
		}
		sort.Strings(result.Missing)
		sort.Strings(result.Recovered)
		return result
	}

	// FOLLOW_ALL：上游集合为准，新增模型进入候选（仍需证据验证）。
	ids := make([]string, 0, len(upstreamByID))
	for id := range upstreamByID {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		result.Selected = append(result.Selected, id)
		if _, ok := selectedByID[id]; !ok {
			result.Added = append(result.Added, id)
		}
	}
	for id := range selectedByID {
		if _, ok := upstreamByID[id]; !ok {
			result.Missing = append(result.Missing, id)
		}
	}
	sort.Strings(result.Added)
	sort.Strings(result.Missing)
	return result
}
