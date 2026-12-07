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
import { describe, expect, it } from 'vitest'

import { isSecretOptionKey } from '../secret-option-keys'

describe('isSecretOptionKey', () => {
  it('matches the backend suffix rules', () => {
    for (const key of [
      'GitHubClientSecret',
      'EmailPassword',
      'WechatPayApiV3Key',
      'monitor_setting.billing_probe_token',
      'costopt_setting.rag_api_key',
    ]) {
      expect(isSecretOptionKey(key), key).toBe(true)
    }
  })

  it('keeps channel-scoped probe tokens secret despite the numeric suffix', () => {
    expect(isSecretOptionKey('monitor_setting.billing_probe_token.1391')).toBe(
      true
    )
    expect(isSecretOptionKey('monitor_setting.billing_probe_token.abc')).toBe(
      false
    )
  })

  it('keeps explicit irregular keys secret', () => {
    expect(isSecretOptionKey('WaffoPublicCert')).toBe(true)
    expect(isSecretOptionKey('WechatPayPublicKey')).toBe(true)
    expect(
      isSecretOptionKey('channel_provider.uterbailian.access_key_id')
    ).toBe(true)
    expect(isSecretOptionKey('channel_provider.bailian.access_key_id')).toBe(
      false
    )
  })

  it('does not mask public values that merely end with key', () => {
    for (const key of [
      'TurnstileSiteKey',
      'StripePublishableKey',
      'payment_setting.epay_platform_public_key',
    ]) {
      expect(isSecretOptionKey(key), key).toBe(false)
    }
  })

  it('does not treat unrelated text as secret', () => {
    expect(isSecretOptionKey('Notice')).toBe(false)
    expect(isSecretOptionKey('quota_setting.trust_quota_usd')).toBe(false)
    expect(isSecretOptionKey('Monkeys')).toBe(false)
  })
})
