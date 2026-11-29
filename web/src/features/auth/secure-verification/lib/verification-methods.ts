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
import type {
  VerificationInput,
  VerificationMethod,
  VerificationMethodOption,
  VerificationRequirements,
} from '../types'

// Contract: the security dialog always renders these three factors in this
// order. Legacy factors keep their place after them so login and enrollment
// flows do not change their existing options.
const METHOD_ORDER: VerificationMethod[] = [
  'passkey',
  'email_code',
  'password',
  '2fa',
  'oauth',
  'session',
]

// These reasons come from server-side administrator switches. A factor
// disabled by the administrator must be absent from the dialog, not rendered
// as a disabled tab that still reveals the factor exists.
const ADMIN_DISABLED_REASONS = new Set([
  'Passkey authentication is disabled.',
  'Password authentication is disabled.',
  'Email sending is not configured.',
])

export function isAdminDisabledVerificationMethod(
  option: VerificationMethodOption
): boolean {
  return ADMIN_DISABLED_REASONS.has(option.reason ?? '')
}

export function orderVerificationMethods(
  methods: VerificationMethodOption[]
): VerificationMethodOption[] {
  const ranks = new Map(METHOD_ORDER.map((method, index) => [method, index]))
  const fallbackRank = METHOD_ORDER.length
  return [...methods].sort((a, b) => {
    const rankA = ranks.get(a.method) ?? fallbackRank
    const rankB = ranks.get(b.method) ?? fallbackRank
    return rankA - rankB
  })
}

export function visibleVerificationMethods(
  methods: VerificationMethodOption[]
): VerificationMethodOption[] {
  return orderVerificationMethods(methods).filter(
    (option) => !isAdminDisabledVerificationMethod(option)
  )
}

export function defaultVerificationInput(
  requirements: VerificationRequirements
): VerificationInput | null {
  const preferred = visibleVerificationMethods(requirements.methods).find(
    (option) => option.available
  )
  switch (preferred?.method) {
    case 'passkey':
      return { method: 'passkey' }
    case 'email_code':
      return { method: 'email_code', code: '' }
    case 'password':
      return { method: 'password', password: '' }
    case '2fa':
      return { method: '2fa', code: '' }
    case 'oauth':
      return {
        method: 'oauth',
        provider: requirements.oauth_providers[0]?.slug ?? '',
      }
    case 'session':
      return { method: 'session' }
    default:
      return null
  }
}
