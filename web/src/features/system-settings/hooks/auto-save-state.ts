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
/**
 * 自动保存进行中的轻量标记。
 *
 * 系统设置的每个字段保存都会经过 useUpdateOption；用户输入停止后的自动保存
 * 不应像手动点击保存一样弹 toast。用计数器而不是布尔值，避免多个表单/多个
 * option 并发写入时提前退出静默状态。
 */

let depth = 0
let pausedDepth = 0

/**
 * 对话框局部草稿编辑期间暂停自动保存。用计数器而非布尔值，避免多个
 * 对话框/嵌套面板同时打开时，先关闭的一个提前恢复落库。
 */
export function pauseAutoSave() {
  pausedDepth += 1
}

export function resumeAutoSave() {
  pausedDepth = Math.max(0, pausedDepth - 1)
}

export function isAutoSavePaused() {
  return pausedDepth > 0
}

export function beginAutoSave() {
  depth += 1
}

export function endAutoSave() {
  depth = Math.max(0, depth - 1)
}

export function isAutoSaving() {
  return depth > 0
}
