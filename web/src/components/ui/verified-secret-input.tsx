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
import {
  SecretInput,
  type SecretInputProps,
} from '@/components/ui/secret-input'
import {
  SecretTextarea,
  type SecretTextareaProps,
} from '@/components/ui/secret-textarea'
import { isMaskedSecret } from '@/lib/secret'

/**
 * 二次揭示能力端口。具体 scope / 后端揭示接口由各业务域的 provider 注入，
 * 输入控件本身只负责按绑定 key 取明文、清除明文和显示验证中状态。
 */
export type SecretDisclosurePort = {
  revealed: Record<string, string>
  pendingKey: string | null
  reveal: (fieldKey: string) => void | Promise<void>
  hide: (fieldKey: string) => void
}

type VerifiedProps = {
  /** 已保存字段的唯一 key；proof 与揭示缓存都按它绑定。 */
  fieldKey?: string
  disclosure: SecretDisclosurePort
}

function resolveRevealProps(
  fieldKey: string | undefined,
  value: string,
  disclosure: SecretDisclosurePort
) {
  if (!fieldKey) {
    return { revealedValue: null, onReveal: undefined, onHide: undefined }
  }
  return {
    revealedValue: disclosure.revealed[fieldKey] ?? null,
    onReveal: isMaskedSecret(value)
      ? () => void disclosure.reveal(fieldKey)
      : undefined,
    onHide: () => disclosure.hide(fieldKey),
    isRevealing: disclosure.pendingKey === fieldKey,
  }
}

/**
 * L1 密钥输入的统一入口（第 14 条）：单次编辑态、单次揭示绑定、单次清除逻辑。
 * 系统设置、渠道分组与个人通知只注入各自的验证 provider，不再各自拼装
 * SecretInput + 揭示按钮 + 明文只读框。
 */
export function VerifiedSecretInput({
  fieldKey,
  disclosure,
  ...props
}: VerifiedProps & SecretInputProps) {
  return (
    <SecretInput
      {...props}
      {...resolveRevealProps(fieldKey, props.value, disclosure)}
    />
  )
}

export function VerifiedSecretTextarea({
  fieldKey,
  disclosure,
  ...props
}: VerifiedProps & SecretTextareaProps) {
  return (
    <SecretTextarea
      {...props}
      {...resolveRevealProps(fieldKey, props.value, disclosure)}
    />
  )
}
