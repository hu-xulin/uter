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
import * as z from 'zod'

export const CREDENTIAL_REF_PATTERN = /^[A-Z][A-Z0-9_]*$/
export const PLACEHOLDER_PATTERN =
  /(\*\*\*|xxxx|changeme|placeholder|your_|todo)/i

/** L0b credential-ref schema; mirrors the Go gate's fail-closed rules. */
export const billingSourceSchema = z.object({
  credentialRef: z
    .string()
    .trim()
    .min(1, 'Bailian V2: ref required')
    .regex(CREDENTIAL_REF_PATTERN, 'Bailian V2: ref format')
    .refine(
      (value) => !PLACEHOLDER_PATTERN.test(value),
      'Bailian V2: ref placeholder'
    ),
  enabled: z.boolean(),
  channelId: z
    .string()
    .trim()
    .refine(
      (value) => value === '' || /^\d+$/.test(value),
      'Bailian V2: channel id format'
    ),
})
export type BillingSourceValues = z.output<typeof billingSourceSchema>

/** L4 override schema; ABSOLUTE and MULTIPLIER both require a positive decimal. */
export const overrideSchema = z.object({
  entryId: z.string().trim().min(1, 'Bailian V2: entry required'),
  mode: z.enum(['ABSOLUTE', 'MULTIPLIER']),
  value: z
    .string()
    .trim()
    .min(1, 'Bailian V2: value required')
    .refine(
      (value) => /^\d+(\.\d+)?$/.test(value) && Number(value) > 0,
      'Bailian V2: value format'
    ),
  currency: z.string().trim(),
})
export type OverrideValues = z.output<typeof overrideSchema>

/** Uter-Router 镜像模式：渠道 ID + 单一开关，走系统设置同一套表单契约。 */
export const uterRouteMirrorSchema = z.object({
  channelId: z
    .string()
    .trim()
    .refine(
      (value) => /^\d+$/.test(value) && Number(value) > 0,
      'Uter-Router mirror: channel id required'
    ),
  enabled: z.boolean(),
})
export type UterRouteMirrorValues = z.output<typeof uterRouteMirrorSchema>
