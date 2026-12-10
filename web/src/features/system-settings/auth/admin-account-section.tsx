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
import { useEffect, useId } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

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
import { Heading } from '@/design-system'
import { VerifiedSecretInput } from '@/features/system-settings/components/verified-secret-input'
import { sanitizeSecretValue } from '@/lib/secret'

import {
  SettingsControlGroup,
  SettingsForm,
} from '../components/settings-form-layout'
import { SettingsPageFormActions } from '../components/settings-page-context'
import { SettingsSection } from '../components/settings-section'
import { useAutoSave } from '../hooks/use-auto-save'
import { useUpdateOption } from '../hooks/use-update-option'
import { shouldSkipSecretWrite } from '../lib/secret-field-guard'

const BAILIAN_ACCESS_KEY_ID_OPTION =
  'channel_provider.uterbailian.access_key_id'
const BAILIAN_ACCESS_KEY_SECRET_OPTION =
  'channel_provider.uterbailian.access_key_secret'

// React Hook Form 把带点的 name 当嵌套路径，表单内部必须用本地字段名；
// 保存时再映射回渠道设置使用的同一组 option key，不引入第二份存储。
const BAILIAN_ACCESS_KEY_OPTION_BY_FIELD = {
  bailianAccessKeyId: BAILIAN_ACCESS_KEY_ID_OPTION,
  bailianAccessKeySecret: BAILIAN_ACCESS_KEY_SECRET_OPTION,
} as const

type BailianAccessKeyField = keyof typeof BAILIAN_ACCESS_KEY_OPTION_BY_FIELD

const adminAccountSchema = z.object({
  AdminAccount: z.string(),
  AdminPassword: z.string(),
  bailianAccessKeyId: z.string(),
  bailianAccessKeySecret: z.string(),
})

type AdminAccountFormValues = z.infer<typeof adminAccountSchema>

type AdminAccountSectionProps = {
  defaultValues: AdminAccountFormValues
}

/**
 * 管理员账号配置项。账号以明文保存；密码与共享的 Uter-Bailian AccessKey
 * 都走系统设置统一的掩码字段流程：后端只下发掩码串，完成二次验证后才按需
 * 取回明文，未改动的值不会回写。管理员账号与密码供外部自动化（WorkBuddy）
 * 读取后登录使用，与 Root 登录凭据相互独立；AccessKey 与渠道设置共用
 * 同一组 option key。
 */
export function AdminAccountSection(props: AdminAccountSectionProps) {
  const { t } = useTranslation()
  const updateOption = useUpdateOption()
  const accessKeyGroupTitleId = useId()

  const form = useForm<AdminAccountFormValues>({
    resolver: zodResolver(adminAccountSchema),
    defaultValues: props.defaultValues,
  })

  useEffect(() => {
    form.reset(props.defaultValues)
  }, [props.defaultValues, form])

  const onSubmit = async (data: AdminAccountFormValues) => {
    const updates: Array<{ key: string; value: string }> = []

    const adminAccount = String(data.AdminAccount ?? '')
    if (adminAccount !== props.defaultValues.AdminAccount) {
      updates.push({ key: 'AdminAccount', value: adminAccount })
    }

    const adminPassword = String(data.AdminPassword ?? '')
    if (
      !shouldSkipSecretWrite(adminPassword) &&
      adminPassword !== props.defaultValues.AdminPassword
    ) {
      updates.push({ key: 'AdminPassword', value: adminPassword })
    }

    // AccessKey 与渠道设置共用同一保存口径：去空白、剥离粘贴时混入的
    // 翻译标签，空串与掩码都代表保留已存值。
    for (const field of Object.keys(
      BAILIAN_ACCESS_KEY_OPTION_BY_FIELD
    ) as BailianAccessKeyField[]) {
      const next = sanitizeSecretValue(String(data[field] ?? '').trim())
      if (shouldSkipSecretWrite(next)) continue
      if (next === props.defaultValues[field]) continue
      updates.push({
        key: BAILIAN_ACCESS_KEY_OPTION_BY_FIELD[field],
        value: next,
      })
    }

    for (const update of updates) {
      await updateOption.mutateAsync(update)
    }
  }

  useAutoSave({ form, onSubmit, mode: 'explicit' })

  return (
    <SettingsSection title={t('Admin Account')}>
      <Form {...form}>
        <SettingsForm onSubmit={form.handleSubmit(onSubmit)} autoComplete='off'>
          <SettingsPageFormActions
            onSave={form.handleSubmit(onSubmit)}
            isSaving={updateOption.isPending}
          />
          <FormField
            control={form.control}
            name='AdminAccount'
            render={({ field }) => (
              <FormItem required>
                <FormLabel>{t('Admin Account')}</FormLabel>
                <FormControl>
                  <Input
                    placeholder={t('Administrator username')}
                    autoComplete='off'
                    {...field}
                  />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name='AdminPassword'
            render={({ field }) => (
              <FormItem>
                <FormLabel>{t('Admin Password')}</FormLabel>
                <FormControl>
                  <VerifiedSecretInput
                    placeholder={t('Admin Password')}
                    value={String(field.value ?? '')}
                    onChange={field.onChange}
                    onBlur={field.onBlur}
                    name={field.name}
                  />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <SettingsControlGroup
            role='group'
            aria-labelledby={accessKeyGroupTitleId}
            className='flex flex-col gap-4 space-y-0 p-4'
          >
            <div className='space-y-1'>
              <Heading
                variant='group-title'
                level={4}
                id={accessKeyGroupTitleId}
              >
                {t('Alibaba Cloud AccessKey')}
              </Heading>
              <p className='text-muted-foreground text-sm'>
                {t(
                  'Used by Model Studio OpenAPI to list region models without console login. A RAM user needs modelstudio:ListModels permission.'
                )}
              </p>
            </div>
            <FormField
              control={form.control}
              name='bailianAccessKeyId'
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('Access Key ID')}</FormLabel>
                  <FormControl>
                    <VerifiedSecretInput
                      optionKey={BAILIAN_ACCESS_KEY_ID_OPTION}
                      placeholder={t('Enter Access Key ID')}
                      value={String(field.value ?? '')}
                      onChange={field.onChange}
                      onBlur={field.onBlur}
                      name={field.name}
                    />
                  </FormControl>
                  <FormDescription>
                    {t(
                      'The Access Key ID is stored masked and revealed only after verification.'
                    )}
                  </FormDescription>
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormField
              control={form.control}
              name='bailianAccessKeySecret'
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('Access Key Secret')}</FormLabel>
                  <FormControl>
                    <VerifiedSecretInput
                      optionKey={BAILIAN_ACCESS_KEY_SECRET_OPTION}
                      placeholder={t('Enter new Access Key Secret to update')}
                      value={String(field.value ?? '')}
                      onChange={field.onChange}
                      onBlur={field.onBlur}
                      name={field.name}
                    />
                  </FormControl>
                  <FormDescription>
                    {t(
                      'Leave blank to keep the existing Access Key Secret. Stored encrypted.'
                    )}
                  </FormDescription>
                  <FormMessage />
                </FormItem>
              )}
            />
          </SettingsControlGroup>
        </SettingsForm>
      </Form>
    </SettingsSection>
  )
}
