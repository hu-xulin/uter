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
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import {
  ADMIN_PERMISSION_ACTIONS,
  ADMIN_PERMISSION_RESOURCES,
  hasPermission,
} from '@/lib/admin-permissions'
import { handleServerError } from '@/lib/handle-server-error'
import { createServerError } from '@/lib/server-error-message'
import { useAuthStore } from '@/stores/auth-store'

import {
  createChannel,
  getChannel,
  publishChannelDraft,
  updateChannel,
  type ChannelUpdatePayload,
} from '../api'
import { ERROR_MESSAGES, SUCCESS_MESSAGES } from '../constants'
import {
  buildDraftCredentialUpdateFields,
  channelPricingVerificationState,
  invalidateChannelDerivedQueries,
  transformFormDataToCreatePayload,
  transformFormDataToUpdatePayload,
  type ChannelFormValues,
} from '../lib'
import type { Channel } from '../types'

type UseChannelMutateFormParams = {
  currentRow?: Channel | null
  isEditing: boolean
  isMultiKeyChannel: boolean
  isUterApiChannel?: boolean
  draftChannelId?: number | null
  upstreamBillingGroup?: string
  upstreamBillingGroupTouched?: boolean
  onSuccess: (promotedDraftId?: number) => void
}

/**
 * The create wizard materialises the draft inside the submit pipeline. React
 * state set in that same event has not necessarily flushed when the mutation
 * starts, so the submitter passes the id explicitly; relying on the prop alone
 * makes the mutation create a second channel and leave the draft behind.
 */
type ChannelMutationVariables = {
  data: ChannelFormValues
  draftChannelId?: number | null
}

const SENSITIVE_UPDATE_FIELDS = [
  'type',
  'key',
  'base_url',
  'openai_organization',
  'param_override',
  'header_override',
  'setting',
  'settings',
  'other',
] satisfies (keyof Channel)[]

const PRICING_VERIFICATION_TIMEOUT_MS = 120_000
const PRICING_VERIFICATION_POLL_MS = 500

/**
 * Uter-API re-verification happens in the same PUT as the channel edit. The
 * async worker must receive the group committed with that edit; relying on a
 * separately written option can race the worker and leaves the channel parked
 * in CHANNEL_SCOPED_PENDING forever. An untouched Uter-API edit therefore still
 * carries the group read back from the server. Explicit operator changes —
 * including clearing the group — are always carried.
 */
export function shouldCarryUpstreamBillingGroup(params: {
  isUterApiChannel?: boolean
  upstreamBillingGroup?: string
  upstreamBillingGroupTouched?: boolean
}): boolean {
  if (params.upstreamBillingGroupTouched) return true
  return Boolean(params.isUterApiChannel && params.upstreamBillingGroup?.trim())
}

/**
 * A managed-channel edit is accepted while its price rows are re-verified in
 * the background. Keep the drawer open until the channel row reports a final
 * pricing mode; otherwise the operator sees "saved" for a channel that is
 * still PENDING and may stay disabled.
 */
async function waitForPricingVerification(
  channelId: number,
  fallbackMessage: string
): Promise<void> {
  const deadline = Date.now() + PRICING_VERIFICATION_TIMEOUT_MS
  while (Date.now() < deadline) {
    const detail = await getChannel(channelId)
    if (!detail.success || !detail.data) {
      throw createServerError(detail, fallbackMessage)
    }
    const state = channelPricingVerificationState(detail.data)
    if (state === 'passed') return
    if (state === 'failed') {
      throw new Error(fallbackMessage)
    }
    await new Promise((resolve) =>
      window.setTimeout(resolve, PRICING_VERIFICATION_POLL_MS)
    )
  }
  throw new Error(fallbackMessage)
}

export function useChannelMutateForm(props: UseChannelMutateFormParams) {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const currentUser = useAuthStore((s) => s.auth.user)
  const canEditSensitive = hasPermission(
    currentUser,
    ADMIN_PERMISSION_RESOURCES.CHANNEL,
    ADMIN_PERMISSION_ACTIONS.SENSITIVE_WRITE
  )

  return useMutation({
    mutationFn: async ({
      data,
      draftChannelId,
    }: ChannelMutationVariables): Promise<{
      messageKey: string
      promotedDraftId?: number
    }> => {
      const effectiveDraftId = draftChannelId ?? props.draftChannelId
      if (props.isEditing && props.currentRow) {
        const payload: ChannelUpdatePayload = transformFormDataToUpdatePayload(
          data,
          props.currentRow.id
        )
        if (!data.key?.trim()) {
          delete payload.key
        }
        if (!canEditSensitive) {
          for (const field of SENSITIVE_UPDATE_FIELDS) {
            delete payload[field]
          }
        }
        if (
          shouldCarryUpstreamBillingGroup({
            isUterApiChannel: props.isUterApiChannel,
            upstreamBillingGroup: props.upstreamBillingGroup,
            upstreamBillingGroupTouched: props.upstreamBillingGroupTouched,
          }) &&
          props.upstreamBillingGroup !== undefined
        ) {
          payload.upstream_billing_group = props.upstreamBillingGroup
        }
        const payloadWithKeyMode =
          canEditSensitive &&
          props.isMultiKeyChannel &&
          data.key?.trim() &&
          data.key_mode
            ? {
                ...payload,
                key_mode: data.key_mode,
              }
            : payload

        const response = await updateChannel(props.currentRow.id, {
          ...payloadWithKeyMode,
          ...(canEditSensitive && props.isMultiKeyChannel
            ? { multi_key_mode: data.multi_key_type }
            : {}),
        })
        if (!response.success) {
          throw createServerError(response, t(ERROR_MESSAGES.UPDATE_FAILED))
        }
        if (response.pricing_verification_pending) {
          await waitForPricingVerification(
            props.currentRow.id,
            t(ERROR_MESSAGES.UPDATE_FAILED)
          )
        }
        return { messageKey: SUCCESS_MESSAGES.UPDATED }
      }

      if (effectiveDraftId) {
        const draftID = effectiveDraftId
        const payload = transformFormDataToUpdatePayload(data, draftID)
        if (!data.key?.trim()) {
          delete payload.key
        }
        if (!canEditSensitive) {
          for (const field of SENSITIVE_UPDATE_FIELDS) {
            delete payload[field]
          }
        }
        // The draft row is created before the operator finishes choosing an
        // Add Mode. Carry the final mode into the last draft update so the
        // backend can set IsMultiKey before publish; relying on the create-time
        // value leaves multi-key drafts published as single-key channels.
        const response = await updateChannel(draftID, {
          ...payload,
          ...buildDraftCredentialUpdateFields(data),
        })
        if (!response.success) {
          throw createServerError(response, t(ERROR_MESSAGES.UPDATE_FAILED))
        }
        const published = await publishChannelDraft(draftID)
        if (!published.success) {
          throw createServerError(published, t(ERROR_MESSAGES.CREATE_FAILED))
        }
        // Publishing promotes the draft row in place: that id is the channel,
        // so the caller must not treat it as an abandoned draft.
        return {
          messageKey: SUCCESS_MESSAGES.CREATED,
          promotedDraftId: draftID,
        }
      }

      const payload = transformFormDataToCreatePayload(data)
      const response = await createChannel(payload)
      if (!response.success) {
        throw createServerError(response, t(ERROR_MESSAGES.CREATE_FAILED))
      }
      return { messageKey: SUCCESS_MESSAGES.CREATED }
    },
    onSuccess: (result) => {
      toast.success(t(result.messageKey))
      invalidateChannelDerivedQueries(queryClient)
      props.onSuccess(result.promotedDraftId)
    },
    onError: (error: unknown) => {
      handleServerError(error, t(ERROR_MESSAGES.CREATE_FAILED))
    },
  })
}
