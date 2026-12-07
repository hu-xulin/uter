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
 * 前端密钥 option 键判定，规则镜像 `common/secret_option_keys.go`。
 *
 * 用途：自动保存时跳过密钥字段，让它们继续走「掩码回显 + 二次验证揭示 +
 * 显式保存」的既有链路。这里只判断键名，不读取也不缓存任何密钥明文。
 *
 * 后端是真源。新增密钥键时后端必须登记；这里同步登记是为了让前端自动保存
 * 不会抢在用户确认之前把密钥写库。公开值豁免与后端 publicOptionKeys 一致。
 */

const explicitSecretKeys = new Set([
  'WechatPayPublicKey',
  'AlipayPublicKey',
  'WaffoPublicCert',
  'WaffoSandboxPublicCert',
  // access_key_id 结尾是 "id"，不匹配任何 secretSuffixes，必须显式登记；
  // 与后端 common/secret_option_keys.go 的登记保持一致。
  'channel_provider.uterbailian.access_key_id',
])

const publicKeys = new Set([
  'TurnstileSiteKey',
  'StripePublishableKey',
  'payment_setting.epay_platform_public_key',
])

const secretSuffixes = [
  'secret',
  'password',
  'privatekey',
  'apikey',
  'token',
  'key',
]

export function isSecretOptionKey(key: string): boolean {
  if (!key) return false
  if (publicKeys.has(key)) return false
  if (explicitSecretKeys.has(key)) return true
  // 按渠道探针令牌以渠道 ID 结尾，不会命中 "token" 后缀兜底；键名本身
  // 必须被识别为密钥，否则自动保存会绕过显式保存/揭示链路。
  if (/^monitor_setting\.billing_probe_token\.[0-9]+$/.test(key)) return true

  const normalized = key.toLowerCase()
  return secretSuffixes.some((suffix) => normalized.endsWith(suffix))
}
