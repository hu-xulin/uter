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
import { isMaskedSecret } from '@/lib/secret'

/**
 * L1 私密凭证字段的写入守卫（统一契约）：
 * - 空串 / 纯空白：用户清空输入框，语义是「保留已存值」，不写空串覆盖。
 * - 掩码串：后端下发的展示值，代表「未修改」，不得当明文回写。
 * - 其余：新明文，允许写入。
 *
 * 该守卫是 L1 字段「空值/掩码 = 保留」语义的单一实现入口，
 * 所有系统设置里的密钥类字段保存前都必须经过它。
 */
export function shouldSkipSecretWrite(
  value: string | undefined | null
): boolean {
  const trimmed = (value ?? '').trim()
  return trimmed === '' || isMaskedSecret(trimmed)
}
