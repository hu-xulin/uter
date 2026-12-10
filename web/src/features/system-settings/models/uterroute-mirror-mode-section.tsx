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
import { zodResolver } from '@hookform/resolvers/zod'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useEffect } from 'react'
import { useForm, useWatch } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { ErrorState } from '@/components/error-state'
import { LoadingState } from '@/components/loading-state'
import { StatusBadge } from '@/components/status-badge'
import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { Switch } from '@/components/ui/switch'
import { handleServerError } from '@/lib/handle-server-error'
import { createServerError } from '@/lib/server-error-message'

import {
  SettingsForm,
  SettingsSwitchContent,
  SettingsSwitchItem,
} from '../components/settings-form-layout'
import {
  SettingsPageFormActions,
  SettingsPageTitleStatusPortal,
} from '../components/settings-page-context'
import { SettingsSection } from '../components/settings-section'
import {
  getUterRouteMirrorMode,
  setUterRouteMirrorMode,
  type MirrorConfigResult,
} from './lib/bailian-v2-config-api'
import {
  type UterRouteMirrorValues,
  uterRouteMirrorSchema,
} from './lib/bailian-v2-config-schema'

type MirrorModeQuery = MirrorConfigResult & { channelId: number }

/** Operator-only opt-in for Uter-Router pure mirror mode (design §11.2 D1-D3, §31). */
export function UterRouteMirrorModeSection() {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const form = useForm<UterRouteMirrorValues>({
    resolver: zodResolver(uterRouteMirrorSchema),
    defaultValues: { channelId: '', enabled: true },
  })

  const channelIdValue = useWatch({ control: form.control, name: 'channelId' })
  const enabled = useWatch({ control: form.control, name: 'enabled' })
  const parsedChannelId = /^\d+$/.test(channelIdValue.trim())
    ? Number(channelIdValue)
    : 0
  const validChannelId = parsedChannelId > 0
  const queryKey = ['uterroute-mirror-mode', parsedChannelId]

  const mirrorMode = useQuery({
    queryKey,
    enabled: validChannelId,
    refetchOnWindowFocus: false,
    queryFn: async (): Promise<MirrorModeQuery> => {
      const result = await getUterRouteMirrorMode(parsedChannelId)
      if (!result.success) {
        throw createServerError(result.message, t('Failed to load settings'))
      }
      return { ...result, channelId: parsedChannelId }
    },
  })

  useEffect(() => {
    if (!mirrorMode.data || mirrorMode.data.channelId !== parsedChannelId) {
      return
    }
    form.setValue('enabled', mirrorMode.data.mirror_mode === true, {
      shouldDirty: false,
    })
  }, [mirrorMode.data, parsedChannelId, form])

  const save = useMutation({
    mutationFn: (input: { channelId: number; enabled: boolean }) =>
      setUterRouteMirrorMode(input.channelId, input.enabled),
    onSuccess: (result, input) => {
      if (!result.success) {
        form.setValue('enabled', mirrorMode.data?.mirror_mode === true, {
          shouldDirty: false,
        })
        toast.error(t(result.message || 'Uter-Router mirror: save failed'))
        return
      }
      form.setValue('enabled', result.mirror_mode === true, {
        shouldDirty: false,
      })
      toast.success(
        t(
          result.mirror_mode === true
            ? 'Uter-Router mirror: enabled'
            : 'Uter-Router mirror: disabled'
        )
      )
      void queryClient.invalidateQueries({
        queryKey: ['uterroute-mirror-mode', input.channelId],
      })
    },
    onError: (error) => {
      form.setValue('enabled', mirrorMode.data?.mirror_mode === true, {
        shouldDirty: false,
      })
      handleServerError(error)
    },
  })

  const onSubmit = (values: UterRouteMirrorValues) => {
    const channelId = Number(values.channelId)
    if (!Number.isInteger(channelId) || channelId <= 0) {
      toast.error(t('Uter-Router mirror: channel id required'))
      return
    }
    save.mutate({ channelId, enabled: values.enabled })
  }

  return (
    <>
      <SettingsPageTitleStatusPortal>
        {validChannelId ? (
          <StatusBadge
            label={t(
              enabled ? 'Uter-Router mirror: on' : 'Uter-Router mirror: off'
            )}
            variant={enabled ? 'success' : 'neutral'}
            copyable={false}
          />
        ) : null}
      </SettingsPageTitleStatusPortal>

      <SettingsSection title={t('Uter-Router mirror mode')}>
        <p className='text-muted-foreground text-sm'>
          {t('Uter-Router mirror: hint')}
        </p>

        <Form {...form}>
          <SettingsForm
            onSubmit={form.handleSubmit(onSubmit)}
            className='gap-4'
          >
            <FormField
              control={form.control}
              name='channelId'
              render={({ field }) => (
                <FormItem className='max-w-xl'>
                  <FormLabel>{t('Uter-Router mirror: channel id')}</FormLabel>
                  <FormControl>
                    <Input
                      inputMode='numeric'
                      placeholder='0'
                      className='text-right font-mono tabular-nums'
                      {...field}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            {validChannelId && mirrorMode.isLoading && <LoadingState inline />}

            {validChannelId && mirrorMode.isError && (
              <ErrorState
                title={t('Failed to load settings')}
                onRetry={() => void mirrorMode.refetch()}
              />
            )}

            <FormField
              control={form.control}
              name='enabled'
              render={({ field }) => (
                <SettingsSwitchItem>
                  <SettingsSwitchContent>
                    <FormLabel>{t('Uter-Router mirror: enable')}</FormLabel>
                    <FormDescription>
                      {t('Uter-Router mirror: hint')}
                    </FormDescription>
                  </SettingsSwitchContent>
                  <FormControl>
                    <Switch
                      checked={field.value}
                      onCheckedChange={field.onChange}
                      disabled={
                        !validChannelId ||
                        mirrorMode.isLoading ||
                        save.isPending
                      }
                    />
                  </FormControl>
                </SettingsSwitchItem>
              )}
            />

            <SettingsPageFormActions
              onSave={() => void form.handleSubmit(onSubmit)()}
              isSaving={save.isPending}
              isSaveDisabled={
                !validChannelId || mirrorMode.isLoading || mirrorMode.isError
              }
            />
          </SettingsForm>
        </Form>
      </SettingsSection>
    </>
  )
}
