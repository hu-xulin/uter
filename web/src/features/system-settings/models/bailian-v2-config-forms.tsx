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
import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'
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
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Switch } from '@/components/ui/switch'
import { handleServerError } from '@/lib/handle-server-error'

import {
  SettingsForm,
  SettingsSwitchContent,
  SettingsSwitchItem,
} from '../components/settings-form-layout'
import {
  setBailianV2BillingSource,
  setBailianV2Override,
} from './lib/bailian-v2-config-api'
import {
  type BillingSourceValues,
  billingSourceSchema,
  type OverrideValues,
  overrideSchema,
} from './lib/bailian-v2-config-schema'

type ConfigFormsProps = {
  entryIds: string[]
  onSaved: () => void
}

/** Operator write entrance: two independent config cards in the settings skeleton. */
export function BailianV2ConfigForms(props: ConfigFormsProps) {
  const { t } = useTranslation()
  const [savingSource, setSavingSource] = useState(false)
  const [savingOverride, setSavingOverride] = useState(false)

  const sourceForm = useForm<BillingSourceValues>({
    resolver: zodResolver(billingSourceSchema),
    defaultValues: { credentialRef: '', enabled: true, channelId: '' },
  })

  const overrideForm = useForm<OverrideValues>({
    resolver: zodResolver(overrideSchema),
    defaultValues: {
      entryId: '',
      mode: 'ABSOLUTE',
      value: '',
      currency: 'USD',
    },
  })

  const saveSource = async (values: BillingSourceValues) => {
    setSavingSource(true)
    try {
      const result = await setBailianV2BillingSource({
        credentialRef: values.credentialRef,
        enabled: values.enabled,
        channelId: values.channelId ? Number(values.channelId) : 0,
      })
      if (!result.success) {
        toast.error(
          t(result.message || 'Bailian V2: billing source save failed')
        )
        return
      }
      toast.success(t('Bailian V2: billing source saved'))
      props.onSaved()
    } catch (error) {
      handleServerError(error)
    } finally {
      setSavingSource(false)
    }
  }

  const saveOverride = async (values: OverrideValues) => {
    setSavingOverride(true)
    try {
      const result = await setBailianV2Override({
        entryId: values.entryId,
        mode: values.mode,
        value: values.value,
        currency: values.currency,
      })
      if (!result.success) {
        toast.error(t(result.message || 'Bailian V2: override save failed'))
        return
      }
      toast.success(t('Bailian V2: override saved'))
      props.onSaved()
    } catch (error) {
      handleServerError(error)
    } finally {
      setSavingOverride(false)
    }
  }

  return (
    <div className='flex flex-col gap-4'>
      <Card>
        <CardHeader>
          <CardTitle>{t('Bailian V2: configure billing source')}</CardTitle>
          <CardDescription>
            {t('Bailian V2: billing source hint')}
          </CardDescription>
        </CardHeader>
        <Form {...sourceForm}>
          <SettingsForm
            onSubmit={sourceForm.handleSubmit(saveSource)}
            className='gap-4'
          >
            <CardContent className='flex flex-col gap-4'>
              <FormField
                control={sourceForm.control}
                name='credentialRef'
                render={({ field }) => (
                  <FormItem className='max-w-xl'>
                    <FormLabel>{t('Bailian V2: credential ref')}</FormLabel>
                    <FormControl>
                      <Input
                        mono
                        placeholder='BAILIAN_BILLING_REF'
                        {...field}
                      />
                    </FormControl>
                    <FormDescription>
                      {t('Bailian V2: credential ref hint')}
                    </FormDescription>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={sourceForm.control}
                name='channelId'
                render={({ field }) => (
                  <FormItem className='max-w-xl'>
                    <FormLabel>{t('Bailian V2: channel id')}</FormLabel>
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

              <FormField
                control={sourceForm.control}
                name='enabled'
                render={({ field }) => (
                  <SettingsSwitchItem>
                    <SettingsSwitchContent>
                      <FormLabel>
                        {t('Bailian V2: billing source enabled')}
                      </FormLabel>
                    </SettingsSwitchContent>
                    <FormControl>
                      <Switch
                        checked={field.value}
                        onCheckedChange={field.onChange}
                      />
                    </FormControl>
                  </SettingsSwitchItem>
                )}
              />
            </CardContent>
            <CardFooter className='justify-end'>
              <Button type='submit' size='sm' disabled={savingSource}>
                {t('Bailian V2: save billing source')}
              </Button>
            </CardFooter>
          </SettingsForm>
        </Form>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>{t('Bailian V2: configure override')}</CardTitle>
          <CardDescription>{t('Bailian V2: override hint')}</CardDescription>
        </CardHeader>
        <Form {...overrideForm}>
          <SettingsForm
            onSubmit={overrideForm.handleSubmit(saveOverride)}
            className='gap-4'
          >
            <CardContent className='flex flex-col gap-4'>
              <FormField
                control={overrideForm.control}
                name='entryId'
                render={({ field }) => (
                  <FormItem className='max-w-xl'>
                    <FormLabel>{t('Bailian V2: entry id')}</FormLabel>
                    <Select value={field.value} onValueChange={field.onChange}>
                      <FormControl>
                        <SelectTrigger>
                          <SelectValue
                            placeholder={t('Bailian V2: select entry')}
                          />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        {props.entryIds.map((entryId) => (
                          <SelectItem key={entryId} value={entryId}>
                            {entryId}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={overrideForm.control}
                name='mode'
                render={({ field }) => (
                  <FormItem className='max-w-xl'>
                    <FormLabel>{t('Bailian V2: override mode')}</FormLabel>
                    <Select value={field.value} onValueChange={field.onChange}>
                      <FormControl>
                        <SelectTrigger>
                          <SelectValue />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        <SelectItem value='ABSOLUTE'>
                          {t('Bailian V2: mode absolute')}
                        </SelectItem>
                        <SelectItem value='MULTIPLIER'>
                          {t('Bailian V2: mode multiplier')}
                        </SelectItem>
                      </SelectContent>
                    </Select>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={overrideForm.control}
                name='value'
                render={({ field }) => (
                  <FormItem className='max-w-xl'>
                    <FormLabel>{t('Bailian V2: override value')}</FormLabel>
                    <FormControl>
                      <Input
                        inputMode='decimal'
                        placeholder='1.0'
                        className='text-right font-mono tabular-nums'
                        {...field}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={overrideForm.control}
                name='currency'
                render={({ field }) => (
                  <FormItem className='max-w-xl'>
                    <FormLabel>{t('Bailian V2: currency')}</FormLabel>
                    <FormControl>
                      <Input mono placeholder='USD' {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </CardContent>
            <CardFooter className='justify-end'>
              <Button type='submit' size='sm' disabled={savingOverride}>
                {t('Bailian V2: save override')}
              </Button>
            </CardFooter>
          </SettingsForm>
        </Form>
      </Card>
    </div>
  )
}
