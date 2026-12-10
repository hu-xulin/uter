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
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { Code2, Eye, ShieldAlert } from '@/components/ui/hugeicon-adapter'
import * as React from 'react'
import { useForm, useWatch, type Resolver } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import * as z from 'zod'

import { JsonCodeEditor } from '@/components/json-code-editor'
import { RiskAcknowledgementDialog } from '@/components/risk-acknowledgement-dialog'
import {
  Alert,
  AlertAction,
  AlertDescription,
  AlertTitle,
} from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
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
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Switch } from '@/components/ui/switch'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { Textarea } from '@/components/ui/textarea'
import { VerifiedSecretInput as SecretInput } from '@/features/system-settings/components/verified-secret-input'
import { formatUserId } from '@/lib/format'
import { handleServerError } from '@/lib/handle-server-error'
import { isMaskedSecret, maskSecret } from '@/lib/secret'
import { cn } from '@/lib/utils'

import { confirmPaymentCompliance } from '../api'
import {
  SettingsForm,
  SettingsSwitchContent,
  SettingsSwitchItem,
} from '../components/settings-form-layout'
import { SettingsPageFormActions } from '../components/settings-page-context'
import { SettingsSection } from '../components/settings-section'
import { useAutoSave } from '../hooks/use-auto-save'
import { useUpdateOption } from '../hooks/use-update-option'
import { shouldSkipSecretWrite } from '../lib/secret-field-guard'
import { safeNumberFieldProps } from '../utils/numeric-field'
import { formatPriceAdjustment } from '../utils/price-adjustment'
import { AlipaySettingsSection } from './alipay-settings-section'
import { AmountDiscountVisualEditor } from './amount-discount-visual-editor'
import { AmountOptionsVisualEditor } from './amount-options-visual-editor'
import { CreemProductsVisualEditor } from './creem-products-visual-editor'
import {
  callbackAddressWarning,
  callbackAddressWarningText,
} from './payment-callback-address'
import { PaymentMethodsVisualEditor } from './payment-methods-visual-editor'
import {
  formatJsonForEditor,
  getJsonError,
  normalizeJsonForComparison,
  removeTrailingSlash,
} from './utils'
import { saveWaffoPancakeConfig } from './waffo-pancake-api'
import {
  WaffoPancakeSettingsSection,
  type WaffoPancakeBinding,
  type WaffoPancakeSettingsValues,
} from './waffo-pancake-settings-section'
import {
  type PayMethod,
  WaffoSettingsSection,
  type WaffoSettingsValues,
} from './waffo-settings-section'
import { WechatPaySettingsSection } from './wechat-pay-settings-section'

function isHttpOriginUrl(value: string) {
  const trimmed = value.trim()
  if (!trimmed) return true

  try {
    const url = new URL(trimmed)
    const isHttpProtocol = url.protocol === 'http:' || url.protocol === 'https:'
    const hasNoPath = url.pathname === '' || url.pathname === '/'
    return isHttpProtocol && hasNoPath && !url.search && !url.hash
  } catch {
    return false
  }
}

// 订单标题前缀的长度与字符约束，与后端 ValidatePaymentOrderTitlePrefix 同源：
// 支付宝 subject 上限 256 字符且禁用特殊字符，微信 description 上限 127 字符，
// 取交集后总标题按 127 算；扣掉最长的「 充值 123456789.99 元」后缀（18 字符），
// 前缀上限为 100 字符。
const ORDER_TITLE_PREFIX_MAX_LENGTH = 100
const ORDER_TITLE_PREFIX_FORBIDDEN_CHARS = /[/=&?#%+<>"'|]/

const paymentSchema = z.object({
  PayAddress: z.string().refine((value) => {
    const trimmed = value.trim()
    if (!trimmed) return true
    return /^https?:\/\//.test(trimmed)
  }, 'Provide a valid callback URL starting with http:// or https://'),
  EpayId: z.string(),
  EpayKey: z.string(),
  EpaySignType: z.enum(['MD5', 'RSA']),
  EpayMerchantPrivateKey: z.string(),
  EpayPlatformPublicKey: z.string(),
  Price: z.coerce.number().min(0),
  MinTopUp: z.coerce.number().min(0),
  // 订单标题前缀（支付宝 subject / 微信 description 的品牌部分）。
  // 规则与后端 operation_setting.ValidatePaymentOrderTitlePrefix 保持一致：
  // 上限 100 字符——微信 description 只有 127 字符，扣掉「 充值 68.80 元」后缀；
  // 且拒绝支付宝明确禁止的特殊字符（会直接导致下单失败）。
  OrderTitlePrefix: z
    .string()
    .max(
      ORDER_TITLE_PREFIX_MAX_LENGTH,
      `Use at most ${ORDER_TITLE_PREFIX_MAX_LENGTH} characters`
    )
    .refine(
      (value) => !ORDER_TITLE_PREFIX_FORBIDDEN_CHARS.test(value),
      'Alipay rejects these characters: / = & ? # % + < > " \' |'
    ),
  CustomCallbackAddress: z
    .string()
    .refine(
      isHttpOriginUrl,
      'Enter only a top-level callback domain, for example https://api.example.com, without any path.'
    ),
  PaymentSiteAddress: z
    .string()
    .refine(
      isHttpOriginUrl,
      'Enter only the site origin, for example https://pay.example.com, without any path.'
    ),
  PayMethods: z.string().superRefine((value, ctx) => {
    const error = getJsonError(value)
    if (error) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        message: error,
      })
    }
  }),
  AmountOptions: z.string().superRefine((value, ctx) => {
    const error = getJsonError(value, (parsed) => Array.isArray(parsed))
    if (error) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        message: error,
      })
    }
  }),
  AmountDiscount: z.string().superRefine((value, ctx) => {
    const error = getJsonError(
      value,
      (parsed) =>
        !!parsed && typeof parsed === 'object' && !Array.isArray(parsed)
    )
    if (error) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        message: error,
      })
    }
  }),
  StripeApiSecret: z.string(),
  StripeWebhookSecret: z.string(),
  StripePriceId: z.string(),
  StripeUnitPrice: z.coerce.number().min(0),
  StripeMinTopUp: z.coerce.number().min(0),
  StripePromotionCodesEnabled: z.boolean(),
  CreemApiKey: z.string(),
  CreemWebhookSecret: z.string(),
  CreemTestMode: z.boolean(),
  CreemProducts: z.string().superRefine((value, ctx) => {
    const error = getJsonError(value, (parsed) => Array.isArray(parsed))
    if (error) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        message: error,
      })
    }
  }),
  WaffoEnabled: z.boolean(),
  WaffoApiKey: z.string(),
  WaffoPrivateKey: z.string(),
  WaffoPublicCert: z.string(),
  WaffoSandboxPublicCert: z.string(),
  WaffoSandboxApiKey: z.string(),
  WaffoSandboxPrivateKey: z.string(),
  WaffoSandbox: z.boolean(),
  WaffoMerchantId: z.string(),
  WaffoCurrency: z.string(),
  WaffoUnitPrice: z.coerce.number().min(0),
  WaffoMinTopUp: z.coerce.number().min(1),
  WaffoNotifyUrl: z.string(),
  WaffoReturnUrl: z.string(),
  WaffoPancakeMerchantID: z.string(),
  WaffoPancakePrivateKey: z.string(),
  WaffoPancakeReturnURL: z.string(),
  // 钱包入口显式开关：关闭后钱包不露出 Waffo Pancake 充值入口（webhook 仍独立结算）。
  WaffoPancakeEnabled: z.boolean(),
  // 支付宝与微信支付（官方直连）的字段同样由本表单持有：页级动作区是 portal，
  // 子配置段若自带表单就会再渲染一个「保存所有设置」按钮，且会形成 form 嵌套 form。
  AlipayEnabled: z.boolean(),
  AlipayAppId: z.string(),
  AlipayGateway: z.string(),
  AlipayPrivateKey: z.string(),
  AlipayPublicKey: z.string(),
  WechatPayEnabled: z.boolean(),
  WechatPayMchId: z.string(),
  WechatPayAppId: z.string(),
  WechatPayApiV3Key: z.string(),
  WechatPaySerialNo: z.string(),
  WechatPayPrivateKey: z.string(),
  WechatPayPublicKey: z.string(),
})

type PaymentFormValues = z.infer<typeof paymentSchema>
type WaffoFormFieldValues = Omit<WaffoSettingsValues, 'WaffoPayMethods'>
type PaymentBaseFormValues = Omit<
  PaymentFormValues,
  keyof WaffoFormFieldValues | keyof WaffoPancakeSettingsValues
>

const CURRENT_COMPLIANCE_TERMS_VERSION = 'v1'
const paymentTabContentClassName = 'mt-6 min-w-0'

type PaymentComplianceDefaults = {
  confirmed: boolean
  termsVersion: string
  confirmedAt: number
  confirmedBy: number
}

type PaymentSettingsSectionProps = {
  defaultValues: PaymentBaseFormValues
  waffoDefaultValues: WaffoSettingsValues
  waffoPancakeDefaultValues: WaffoPancakeSettingsValues
  waffoPancakeProvisionedStoreID?: string
  waffoPancakeProvisionedProductID?: string
  complianceDefaults: PaymentComplianceDefaults
}

function parseWaffoPayMethods(value: string): PayMethod[] {
  try {
    const parsed = JSON.parse(value || '[]')
    return Array.isArray(parsed) ? parsed : []
  } catch {
    return []
  }
}

export function PaymentSettingsSection({
  defaultValues,
  waffoDefaultValues,
  waffoPancakeDefaultValues,
  waffoPancakeProvisionedStoreID,
  waffoPancakeProvisionedProductID,
  complianceDefaults,
}: PaymentSettingsSectionProps) {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const updateOption = useUpdateOption()
  const initialFormValues = React.useMemo<PaymentFormValues>(
    () => ({
      ...defaultValues,
      ...waffoDefaultValues,
      ...waffoPancakeDefaultValues,
    }),
    [defaultValues, waffoDefaultValues, waffoPancakeDefaultValues]
  )
  const [initialValues, setInitialValues] =
    React.useState<PaymentFormValues>(initialFormValues)
  const defaultsSignature = React.useMemo(
    () => JSON.stringify(initialFormValues),
    [initialFormValues]
  )

  const [payMethodsVisualMode, setPayMethodsVisualMode] = React.useState(true)
  const [amountOptionsVisualMode, setAmountOptionsVisualMode] =
    React.useState(true)
  const [amountDiscountVisualMode, setAmountDiscountVisualMode] =
    React.useState(true)
  const [creemProductsVisualMode, setCreemProductsVisualMode] =
    React.useState(true)
  const [showComplianceDialog, setShowComplianceDialog] = React.useState(false)
  const [waffoPayMethods, setWaffoPayMethods] = React.useState<PayMethod[]>(
    () => parseWaffoPayMethods(waffoDefaultValues.WaffoPayMethods)
  )
  const [waffoPancakeSelection, setWaffoPancakeSelection] =
    React.useState<WaffoPancakeBinding>({
      storeID: waffoPancakeProvisionedStoreID ?? '',
      productID: waffoPancakeProvisionedProductID ?? '',
    })
  const [waffoPancakeSavedBinding, setWaffoPancakeSavedBinding] =
    React.useState<WaffoPancakeBinding>({
      storeID: waffoPancakeProvisionedStoreID ?? '',
      productID: waffoPancakeProvisionedProductID ?? '',
    })

  const [prevWaffoPayMethods, setPrevWaffoPayMethods] = React.useState(
    waffoDefaultValues.WaffoPayMethods
  )
  if (prevWaffoPayMethods !== waffoDefaultValues.WaffoPayMethods) {
    setPrevWaffoPayMethods(waffoDefaultValues.WaffoPayMethods)
    setWaffoPayMethods(parseWaffoPayMethods(waffoDefaultValues.WaffoPayMethods))
  }

  const nextWaffoPancakeBinding = {
    storeID: waffoPancakeProvisionedStoreID ?? '',
    productID: waffoPancakeProvisionedProductID ?? '',
  }
  const [prevWaffoPancakeBinding, setPrevWaffoPancakeBinding] = React.useState(
    nextWaffoPancakeBinding
  )
  if (
    prevWaffoPancakeBinding.storeID !== nextWaffoPancakeBinding.storeID ||
    prevWaffoPancakeBinding.productID !== nextWaffoPancakeBinding.productID
  ) {
    setPrevWaffoPancakeBinding(nextWaffoPancakeBinding)
    setWaffoPancakeSelection(nextWaffoPancakeBinding)
    setWaffoPancakeSavedBinding(nextWaffoPancakeBinding)
  }

  const complianceStatements = React.useMemo(
    () => [
      t(
        'You have legally obtained authorization for the connected model APIs, accounts, keys, and quotas.'
      ),
      t(
        'You commit to using upstream APIs, accounts, keys, quotas, and service capabilities only within the scope of lawful authorization obtained from upstream service providers, model service providers, or relevant rights holders, and will not conduct unauthorized resale, trafficking, distribution, or other non-compliant commercialization.'
      ),
      t(
        'If you provide generative AI services to the public in mainland China, you will fulfill legal obligations including filing, security assessment, content safety, complaint handling, generated content labeling, log retention, and personal information protection.'
      ),
      t(
        'You commit not to use this system to implement, assist with, or indirectly implement acts that violate applicable laws and regulations, regulatory requirements, platform rules, public interests, or the lawful rights and interests of third parties.'
      ),
      t(
        'You understand and independently bear legal responsibility arising from deployment, operation, and charging behavior.'
      ),
      t(
        'You understand this compliance reminder is only for risk notice and does not constitute legal advice, a compliance review conclusion, or a guarantee of the legality of your use of this system; you should consult professional legal or compliance advisors based on your actual business scenario.'
      ),
    ],
    [t]
  )

  const complianceRequiredText = t(
    'I have read and understood the above compliance reminder, acknowledge the related legal risks, and confirm that I bear legal responsibility arising from deployment, operation, and charging behavior.'
  )
  const complianceRequiredTextParts = React.useMemo(
    () => [
      {
        type: 'input' as const,
        text: t('I have read and understood the above compliance reminder'),
      },
      { type: 'static' as const, text: t('，') },
      {
        type: 'input' as const,
        text: t('acknowledge the related legal risks'),
      },
      { type: 'static' as const, text: t('，and ') },
      {
        type: 'input' as const,
        text: t(
          'confirm that I bear legal responsibility arising from deployment'
        ),
      },
      { type: 'static' as const, text: t('、') },
      {
        type: 'input' as const,
        text: t('operation and charging behavior'),
      },
    ],
    [t]
  )

  const complianceConfirmed =
    complianceDefaults.confirmed &&
    complianceDefaults.termsVersion === CURRENT_COMPLIANCE_TERMS_VERSION

  const confirmComplianceMutation = useMutation({
    mutationFn: confirmPaymentCompliance,
    onSuccess: (data) => {
      if (data.success) {
        toast.success(t('Compliance confirmed successfully'))
        setShowComplianceDialog(false)
        queryClient.invalidateQueries({ queryKey: ['system-options'] })
      } else {
        handleServerError(data, t('Failed to confirm compliance'))
      }
    },
    onError: (error: Error) => {
      handleServerError(error, t('Failed to confirm compliance'))
    },
  })

  const form = useForm<PaymentFormValues>({
    resolver: zodResolver(paymentSchema) as Resolver<PaymentFormValues>,
    mode: 'onChange', // Enable real-time validation
    defaultValues: {
      ...initialFormValues,
      PayMethods: formatJsonForEditor(initialFormValues.PayMethods),
      AmountOptions: formatJsonForEditor(initialFormValues.AmountOptions),
      AmountDiscount: formatJsonForEditor(initialFormValues.AmountDiscount),
      CreemProducts: formatJsonForEditor(initialFormValues.CreemProducts),
    },
  })

  const { isSubmitting } = form.formState

  const setPaymentValue = React.useCallback(
    (
      key: keyof PaymentFormValues,
      value: PaymentFormValues[keyof PaymentFormValues]
    ) => {
      form.setValue(
        key as Parameters<typeof form.setValue>[0],
        value as Parameters<typeof form.setValue>[1],
        {
          shouldDirty: true,
          shouldValidate: true,
        }
      )
    },
    [form]
  )

  const setWaffoValue = React.useCallback(
    <K extends keyof WaffoFormFieldValues>(
      key: K,
      value: WaffoFormFieldValues[K]
    ) => {
      setPaymentValue(
        key as keyof PaymentFormValues,
        value as PaymentFormValues[keyof PaymentFormValues]
      )
    },
    [setPaymentValue]
  )

  const setWaffoPancakeValue = React.useCallback(
    <K extends keyof WaffoPancakeSettingsValues>(
      key: K,
      value: WaffoPancakeSettingsValues[K]
    ) => {
      setPaymentValue(
        key as keyof PaymentFormValues,
        value as PaymentFormValues[keyof PaymentFormValues]
      )
    },
    [setPaymentValue]
  )

  const [prevDefaultsSignature, setPrevDefaultsSignature] =
    React.useState(defaultsSignature)
  if (prevDefaultsSignature !== defaultsSignature) {
    setPrevDefaultsSignature(defaultsSignature)
    setInitialValues(JSON.parse(defaultsSignature) as PaymentFormValues)
  }

  React.useEffect(() => {
    const parsedDefaults = JSON.parse(defaultsSignature) as PaymentFormValues
    form.reset({
      ...parsedDefaults,
      PayMethods: formatJsonForEditor(parsedDefaults.PayMethods),
      AmountOptions: formatJsonForEditor(parsedDefaults.AmountOptions),
      AmountDiscount: formatJsonForEditor(parsedDefaults.AmountDiscount),
      CreemProducts: formatJsonForEditor(parsedDefaults.CreemProducts),
    })
  }, [defaultsSignature, form])

  const onSubmit = async (values: PaymentFormValues) => {
    const sanitized = {
      PayAddress: removeTrailingSlash(values.PayAddress),
      EpayId: values.EpayId.trim(),
      EpayKey: values.EpayKey.trim(),
      EpaySignType: values.EpaySignType,
      EpayMerchantPrivateKey: values.EpayMerchantPrivateKey.trim(),
      EpayPlatformPublicKey: values.EpayPlatformPublicKey.trim(),
      Price: values.Price,
      MinTopUp: values.MinTopUp,
      OrderTitlePrefix: values.OrderTitlePrefix.trim(),
      CustomCallbackAddress: removeTrailingSlash(values.CustomCallbackAddress),
      PaymentSiteAddress: removeTrailingSlash(values.PaymentSiteAddress),
      PayMethods: values.PayMethods.trim(),
      AmountOptions: values.AmountOptions.trim(),
      AmountDiscount: values.AmountDiscount.trim(),
      StripeApiSecret: values.StripeApiSecret.trim(),
      StripeWebhookSecret: values.StripeWebhookSecret.trim(),
      StripePriceId: values.StripePriceId.trim(),
      StripeUnitPrice: values.StripeUnitPrice,
      StripeMinTopUp: values.StripeMinTopUp,
      StripePromotionCodesEnabled: values.StripePromotionCodesEnabled,
      CreemApiKey: values.CreemApiKey.trim(),
      CreemWebhookSecret: values.CreemWebhookSecret.trim(),
      CreemTestMode: values.CreemTestMode,
      CreemProducts: values.CreemProducts.trim(),
      WaffoEnabled: values.WaffoEnabled,
      WaffoSandbox: values.WaffoSandbox,
      WaffoMerchantId: values.WaffoMerchantId.trim(),
      WaffoCurrency: values.WaffoCurrency.trim() || 'USD',
      WaffoUnitPrice: values.WaffoUnitPrice,
      WaffoMinTopUp: values.WaffoMinTopUp,
      WaffoNotifyUrl: values.WaffoNotifyUrl.trim(),
      WaffoReturnUrl: values.WaffoReturnUrl.trim(),
      WaffoPublicCert: values.WaffoPublicCert.trim(),
      WaffoSandboxPublicCert: values.WaffoSandboxPublicCert.trim(),
      WaffoApiKey: values.WaffoApiKey.trim(),
      WaffoPrivateKey: values.WaffoPrivateKey.trim(),
      WaffoSandboxApiKey: values.WaffoSandboxApiKey.trim(),
      WaffoSandboxPrivateKey: values.WaffoSandboxPrivateKey.trim(),
      WaffoPayMethods: JSON.stringify(waffoPayMethods),
      WaffoPancakeMerchantID: values.WaffoPancakeMerchantID.trim(),
      WaffoPancakePrivateKey: values.WaffoPancakePrivateKey.trim(),
      WaffoPancakeReturnURL: removeTrailingSlash(
        values.WaffoPancakeReturnURL.trim()
      ),
      WaffoPancakeEnabled: values.WaffoPancakeEnabled,
      AlipayEnabled: values.AlipayEnabled,
      AlipayAppId: values.AlipayAppId.trim(),
      AlipayGateway: values.AlipayGateway.trim(),
      AlipayPrivateKey: values.AlipayPrivateKey.trim(),
      AlipayPublicKey: values.AlipayPublicKey.trim(),
      WechatPayEnabled: values.WechatPayEnabled,
      WechatPayMchId: values.WechatPayMchId.trim(),
      WechatPayAppId: values.WechatPayAppId.trim(),
      WechatPayApiV3Key: values.WechatPayApiV3Key.trim(),
      WechatPaySerialNo: values.WechatPaySerialNo.trim(),
      WechatPayPrivateKey: values.WechatPayPrivateKey.trim(),
      WechatPayPublicKey: values.WechatPayPublicKey.trim(),
    }

    const initial = {
      PayAddress: removeTrailingSlash(initialValues.PayAddress),
      EpayId: initialValues.EpayId.trim(),
      EpayKey: initialValues.EpayKey.trim(),
      EpaySignType: initialValues.EpaySignType,
      EpayMerchantPrivateKey: initialValues.EpayMerchantPrivateKey.trim(),
      EpayPlatformPublicKey: initialValues.EpayPlatformPublicKey.trim(),
      Price: initialValues.Price,
      MinTopUp: initialValues.MinTopUp,
      OrderTitlePrefix: initialValues.OrderTitlePrefix.trim(),
      CustomCallbackAddress: removeTrailingSlash(
        initialValues.CustomCallbackAddress
      ),
      PaymentSiteAddress: removeTrailingSlash(initialValues.PaymentSiteAddress),
      PayMethods: initialValues.PayMethods.trim(),
      AmountOptions: initialValues.AmountOptions.trim(),
      AmountDiscount: initialValues.AmountDiscount.trim(),
      StripeApiSecret: initialValues.StripeApiSecret.trim(),
      StripeWebhookSecret: initialValues.StripeWebhookSecret.trim(),
      StripePriceId: initialValues.StripePriceId.trim(),
      StripeUnitPrice: initialValues.StripeUnitPrice,
      StripeMinTopUp: initialValues.StripeMinTopUp,
      StripePromotionCodesEnabled: initialValues.StripePromotionCodesEnabled,
      CreemApiKey: initialValues.CreemApiKey.trim(),
      CreemWebhookSecret: initialValues.CreemWebhookSecret.trim(),
      CreemTestMode: initialValues.CreemTestMode,
      CreemProducts: initialValues.CreemProducts.trim(),
      WaffoEnabled: initialValues.WaffoEnabled,
      WaffoSandbox: initialValues.WaffoSandbox,
      WaffoMerchantId: initialValues.WaffoMerchantId.trim(),
      WaffoCurrency: initialValues.WaffoCurrency.trim() || 'USD',
      WaffoUnitPrice: initialValues.WaffoUnitPrice,
      WaffoMinTopUp: initialValues.WaffoMinTopUp,
      WaffoNotifyUrl: initialValues.WaffoNotifyUrl.trim(),
      WaffoReturnUrl: initialValues.WaffoReturnUrl.trim(),
      WaffoPublicCert: initialValues.WaffoPublicCert.trim(),
      WaffoSandboxPublicCert: initialValues.WaffoSandboxPublicCert.trim(),
      WaffoApiKey: initialValues.WaffoApiKey.trim(),
      WaffoPrivateKey: initialValues.WaffoPrivateKey.trim(),
      WaffoSandboxApiKey: initialValues.WaffoSandboxApiKey.trim(),
      WaffoSandboxPrivateKey: initialValues.WaffoSandboxPrivateKey.trim(),
      WaffoPayMethods: JSON.stringify(
        parseWaffoPayMethods(waffoDefaultValues.WaffoPayMethods)
      ),
      WaffoPancakeMerchantID: initialValues.WaffoPancakeMerchantID.trim(),
      WaffoPancakePrivateKey: initialValues.WaffoPancakePrivateKey.trim(),
      WaffoPancakeReturnURL: removeTrailingSlash(
        initialValues.WaffoPancakeReturnURL.trim()
      ),
      WaffoPancakeEnabled: initialValues.WaffoPancakeEnabled,
      AlipayEnabled: initialValues.AlipayEnabled,
      AlipayAppId: initialValues.AlipayAppId.trim(),
      AlipayGateway: initialValues.AlipayGateway.trim(),
      AlipayPrivateKey: initialValues.AlipayPrivateKey.trim(),
      AlipayPublicKey: initialValues.AlipayPublicKey.trim(),
      WechatPayEnabled: initialValues.WechatPayEnabled,
      WechatPayMchId: initialValues.WechatPayMchId.trim(),
      WechatPayAppId: initialValues.WechatPayAppId.trim(),
      WechatPayApiV3Key: initialValues.WechatPayApiV3Key.trim(),
      WechatPaySerialNo: initialValues.WechatPaySerialNo.trim(),
      WechatPayPrivateKey: initialValues.WechatPayPrivateKey.trim(),
      WechatPayPublicKey: initialValues.WechatPayPublicKey.trim(),
    }

    const updates: Array<{ key: string; value: string | number | boolean }> = []

    if (sanitized.PayAddress !== initial.PayAddress) {
      updates.push({ key: 'PayAddress', value: sanitized.PayAddress })
    }

    if (sanitized.EpayId !== initial.EpayId) {
      updates.push({ key: 'EpayId', value: sanitized.EpayId })
    }

    if (
      sanitized.EpayKey &&
      !isMaskedSecret(sanitized.EpayKey) &&
      sanitized.EpayKey !== initial.EpayKey
    ) {
      updates.push({ key: 'EpayKey', value: sanitized.EpayKey })
    }

    if (sanitized.EpaySignType !== initial.EpaySignType) {
      updates.push({
        key: 'payment_setting.epay_sign_type',
        value: sanitized.EpaySignType,
      })
    }

    if (
      sanitized.EpayMerchantPrivateKey &&
      !isMaskedSecret(sanitized.EpayMerchantPrivateKey) &&
      sanitized.EpayMerchantPrivateKey !== initial.EpayMerchantPrivateKey
    ) {
      updates.push({
        key: 'payment_setting.epay_merchant_private_key',
        value: sanitized.EpayMerchantPrivateKey,
      })
    }

    if (
      sanitized.EpayPlatformPublicKey &&
      sanitized.EpayPlatformPublicKey !== initial.EpayPlatformPublicKey
    ) {
      updates.push({
        key: 'payment_setting.epay_platform_public_key',
        value: sanitized.EpayPlatformPublicKey,
      })
    }

    if (sanitized.Price !== initial.Price) {
      updates.push({ key: 'Price', value: sanitized.Price })
    }

    if (sanitized.MinTopUp !== initial.MinTopUp) {
      updates.push({ key: 'MinTopUp', value: sanitized.MinTopUp })
    }

    if (sanitized.OrderTitlePrefix !== initial.OrderTitlePrefix) {
      updates.push({
        key: 'payment_setting.order_title_prefix',
        value: sanitized.OrderTitlePrefix,
      })
    }

    if (sanitized.CustomCallbackAddress !== initial.CustomCallbackAddress) {
      updates.push({
        key: 'CustomCallbackAddress',
        value: sanitized.CustomCallbackAddress,
      })
    }

    if (sanitized.PaymentSiteAddress !== initial.PaymentSiteAddress) {
      updates.push({
        key: 'PaymentSiteAddress',
        value: sanitized.PaymentSiteAddress,
      })
    }

    if (
      normalizeJsonForComparison(sanitized.PayMethods) !==
      normalizeJsonForComparison(initial.PayMethods)
    ) {
      updates.push({ key: 'PayMethods', value: sanitized.PayMethods })
    }

    if (
      normalizeJsonForComparison(sanitized.AmountOptions) !==
      normalizeJsonForComparison(initial.AmountOptions)
    ) {
      updates.push({
        key: 'payment_setting.amount_options',
        value: sanitized.AmountOptions,
      })
    }

    if (
      normalizeJsonForComparison(sanitized.AmountDiscount) !==
      normalizeJsonForComparison(initial.AmountDiscount)
    ) {
      updates.push({
        key: 'payment_setting.amount_discount',
        value: sanitized.AmountDiscount,
      })
    }

    if (
      sanitized.StripeApiSecret &&
      !isMaskedSecret(sanitized.StripeApiSecret) &&
      sanitized.StripeApiSecret !== initial.StripeApiSecret
    ) {
      updates.push({ key: 'StripeApiSecret', value: sanitized.StripeApiSecret })
    }

    if (
      sanitized.StripeWebhookSecret &&
      !isMaskedSecret(sanitized.StripeWebhookSecret) &&
      sanitized.StripeWebhookSecret !== initial.StripeWebhookSecret
    ) {
      updates.push({
        key: 'StripeWebhookSecret',
        value: sanitized.StripeWebhookSecret,
      })
    }

    if (sanitized.StripePriceId !== initial.StripePriceId) {
      updates.push({ key: 'StripePriceId', value: sanitized.StripePriceId })
    }

    if (sanitized.StripeUnitPrice !== initial.StripeUnitPrice) {
      updates.push({ key: 'StripeUnitPrice', value: sanitized.StripeUnitPrice })
    }

    if (sanitized.StripeMinTopUp !== initial.StripeMinTopUp) {
      updates.push({ key: 'StripeMinTopUp', value: sanitized.StripeMinTopUp })
    }

    if (
      sanitized.StripePromotionCodesEnabled !==
      initial.StripePromotionCodesEnabled
    ) {
      updates.push({
        key: 'StripePromotionCodesEnabled',
        value: sanitized.StripePromotionCodesEnabled,
      })
    }

    if (
      sanitized.CreemApiKey &&
      !isMaskedSecret(sanitized.CreemApiKey) &&
      sanitized.CreemApiKey !== initial.CreemApiKey
    ) {
      updates.push({ key: 'CreemApiKey', value: sanitized.CreemApiKey })
    }

    if (
      !shouldSkipSecretWrite(sanitized.CreemWebhookSecret) &&
      sanitized.CreemWebhookSecret !== initial.CreemWebhookSecret
    ) {
      updates.push({
        key: 'CreemWebhookSecret',
        value: sanitized.CreemWebhookSecret,
      })
    }

    if (sanitized.CreemTestMode !== initial.CreemTestMode) {
      updates.push({ key: 'CreemTestMode', value: sanitized.CreemTestMode })
    }

    if (
      normalizeJsonForComparison(sanitized.CreemProducts) !==
      normalizeJsonForComparison(initial.CreemProducts)
    ) {
      updates.push({ key: 'CreemProducts', value: sanitized.CreemProducts })
    }

    if (sanitized.WaffoEnabled !== initial.WaffoEnabled) {
      updates.push({ key: 'WaffoEnabled', value: sanitized.WaffoEnabled })
    }

    if (sanitized.WaffoSandbox !== initial.WaffoSandbox) {
      updates.push({ key: 'WaffoSandbox', value: sanitized.WaffoSandbox })
    }

    if (sanitized.WaffoMerchantId !== initial.WaffoMerchantId) {
      updates.push({ key: 'WaffoMerchantId', value: sanitized.WaffoMerchantId })
    }

    if (sanitized.WaffoCurrency !== initial.WaffoCurrency) {
      updates.push({ key: 'WaffoCurrency', value: sanitized.WaffoCurrency })
    }

    if (sanitized.WaffoUnitPrice !== initial.WaffoUnitPrice) {
      updates.push({ key: 'WaffoUnitPrice', value: sanitized.WaffoUnitPrice })
    }

    if (sanitized.WaffoMinTopUp !== initial.WaffoMinTopUp) {
      updates.push({ key: 'WaffoMinTopUp', value: sanitized.WaffoMinTopUp })
    }

    if (sanitized.WaffoNotifyUrl !== initial.WaffoNotifyUrl) {
      updates.push({ key: 'WaffoNotifyUrl', value: sanitized.WaffoNotifyUrl })
    }

    if (sanitized.WaffoReturnUrl !== initial.WaffoReturnUrl) {
      updates.push({ key: 'WaffoReturnUrl', value: sanitized.WaffoReturnUrl })
    }

    // 公钥证书与私钥同等待遇：掩码串是后端下发的展示值，不是新值。
    if (
      sanitized.WaffoPublicCert &&
      !isMaskedSecret(sanitized.WaffoPublicCert)
    ) {
      updates.push({ key: 'WaffoPublicCert', value: sanitized.WaffoPublicCert })
    }

    if (
      sanitized.WaffoSandboxPublicCert &&
      !isMaskedSecret(sanitized.WaffoSandboxPublicCert)
    ) {
      updates.push({
        key: 'WaffoSandboxPublicCert',
        value: sanitized.WaffoSandboxPublicCert,
      })
    }

    // 掩码串是后端下发的展示值，不是新密钥：一律不当新值提交。
    if (sanitized.WaffoApiKey && !isMaskedSecret(sanitized.WaffoApiKey)) {
      updates.push({ key: 'WaffoApiKey', value: sanitized.WaffoApiKey })
    }

    if (
      sanitized.WaffoPrivateKey &&
      !isMaskedSecret(sanitized.WaffoPrivateKey)
    ) {
      updates.push({ key: 'WaffoPrivateKey', value: sanitized.WaffoPrivateKey })
    }

    if (
      sanitized.WaffoSandboxApiKey &&
      !isMaskedSecret(sanitized.WaffoSandboxApiKey)
    ) {
      updates.push({
        key: 'WaffoSandboxApiKey',
        value: sanitized.WaffoSandboxApiKey,
      })
    }

    if (
      sanitized.WaffoSandboxPrivateKey &&
      !isMaskedSecret(sanitized.WaffoSandboxPrivateKey)
    ) {
      updates.push({
        key: 'WaffoSandboxPrivateKey',
        value: sanitized.WaffoSandboxPrivateKey,
      })
    }

    if (
      normalizeJsonForComparison(sanitized.WaffoPayMethods) !==
      normalizeJsonForComparison(initial.WaffoPayMethods)
    ) {
      updates.push({ key: 'WaffoPayMethods', value: sanitized.WaffoPayMethods })
    }

    if (sanitized.AlipayEnabled !== initial.AlipayEnabled) {
      updates.push({ key: 'AlipayEnabled', value: sanitized.AlipayEnabled })
    }

    if (sanitized.AlipayAppId !== initial.AlipayAppId) {
      updates.push({ key: 'AlipayAppId', value: sanitized.AlipayAppId })
    }

    if (sanitized.AlipayGateway !== initial.AlipayGateway) {
      updates.push({ key: 'AlipayGateway', value: sanitized.AlipayGateway })
    }

    // 密钥字段：掩码串是后端下发的展示值，不是新密钥，一律跳过以保留库中已存值。
    if (
      sanitized.AlipayPrivateKey !== initial.AlipayPrivateKey &&
      !isMaskedSecret(sanitized.AlipayPrivateKey)
    ) {
      updates.push({
        key: 'AlipayPrivateKey',
        value: sanitized.AlipayPrivateKey,
      })
    }

    if (
      sanitized.AlipayPublicKey !== initial.AlipayPublicKey &&
      !isMaskedSecret(sanitized.AlipayPublicKey)
    ) {
      updates.push({ key: 'AlipayPublicKey', value: sanitized.AlipayPublicKey })
    }

    if (sanitized.WechatPayEnabled !== initial.WechatPayEnabled) {
      updates.push({
        key: 'WechatPayEnabled',
        value: sanitized.WechatPayEnabled,
      })
    }

    if (sanitized.WechatPayMchId !== initial.WechatPayMchId) {
      updates.push({ key: 'WechatPayMchId', value: sanitized.WechatPayMchId })
    }

    if (sanitized.WechatPayAppId !== initial.WechatPayAppId) {
      updates.push({ key: 'WechatPayAppId', value: sanitized.WechatPayAppId })
    }

    if (
      sanitized.WechatPayApiV3Key !== initial.WechatPayApiV3Key &&
      !isMaskedSecret(sanitized.WechatPayApiV3Key)
    ) {
      updates.push({
        key: 'WechatPayApiV3Key',
        value: sanitized.WechatPayApiV3Key,
      })
    }

    if (sanitized.WechatPaySerialNo !== initial.WechatPaySerialNo) {
      updates.push({
        key: 'WechatPaySerialNo',
        value: sanitized.WechatPaySerialNo,
      })
    }

    if (
      sanitized.WechatPayPrivateKey !== initial.WechatPayPrivateKey &&
      !isMaskedSecret(sanitized.WechatPayPrivateKey)
    ) {
      updates.push({
        key: 'WechatPayPrivateKey',
        value: sanitized.WechatPayPrivateKey,
      })
    }

    if (
      sanitized.WechatPayPublicKey !== initial.WechatPayPublicKey &&
      !isMaskedSecret(sanitized.WechatPayPublicKey)
    ) {
      updates.push({
        key: 'WechatPayPublicKey',
        value: sanitized.WechatPayPublicKey,
      })
    }

    if (sanitized.WaffoPancakeEnabled !== initial.WaffoPancakeEnabled) {
      updates.push({
        key: 'WaffoPancakeEnabled',
        value: sanitized.WaffoPancakeEnabled,
      })
    }

    const hasWaffoPancakeChanges =
      sanitized.WaffoPancakeMerchantID !== initial.WaffoPancakeMerchantID ||
      // 掩码串代表「已保存但未修改」，不构成变更。
      (sanitized.WaffoPancakePrivateKey.length > 0 &&
        !isMaskedSecret(sanitized.WaffoPancakePrivateKey)) ||
      sanitized.WaffoPancakeReturnURL !== initial.WaffoPancakeReturnURL ||
      waffoPancakeSelection.storeID !== waffoPancakeSavedBinding.storeID ||
      waffoPancakeSelection.productID !== waffoPancakeSavedBinding.productID

    if (updates.length === 0 && !hasWaffoPancakeChanges) {
      toast.info(t('No changes to save'))
      return
    }

    for (const update of updates) {
      await updateOption.mutateAsync(update)
    }
    // 保存后密钥字段回到掩码展示态：明文不留在表单内存里，也不会在
    // 下一次保存时被当作「未修改值」与掩码串比对。与 SecretInput 的约定一致。
    form.reset({
      ...values,
      EpayKey: maskSecret(values.EpayKey),
      EpayMerchantPrivateKey: maskSecret(values.EpayMerchantPrivateKey),
      StripeApiSecret: maskSecret(values.StripeApiSecret),
      StripeWebhookSecret: maskSecret(values.StripeWebhookSecret),
      CreemApiKey: maskSecret(values.CreemApiKey),
      CreemWebhookSecret: maskSecret(values.CreemWebhookSecret),
      WaffoApiKey: maskSecret(values.WaffoApiKey),
      WaffoPrivateKey: maskSecret(values.WaffoPrivateKey),
      // 公钥证书与私钥同等待遇：保存后同样只留掩码串。
      WaffoPublicCert: maskSecret(values.WaffoPublicCert),
      WaffoSandboxApiKey: maskSecret(values.WaffoSandboxApiKey),
      WaffoSandboxPrivateKey: maskSecret(values.WaffoSandboxPrivateKey),
      WaffoSandboxPublicCert: maskSecret(values.WaffoSandboxPublicCert),
      WaffoPancakePrivateKey: maskSecret(values.WaffoPancakePrivateKey),
      // 支付宝 / 微信支付的密钥与证书同等待遇：保存后只留掩码串，明文不驻留表单。
      AlipayPrivateKey: maskSecret(values.AlipayPrivateKey),
      AlipayPublicKey: maskSecret(values.AlipayPublicKey),
      WechatPayApiV3Key: maskSecret(values.WechatPayApiV3Key),
      WechatPayPrivateKey: maskSecret(values.WechatPayPrivateKey),
      WechatPayPublicKey: maskSecret(values.WechatPayPublicKey),
    })

    if (!hasWaffoPancakeChanges) {
      return
    }

    if (!sanitized.WaffoPancakeMerchantID) {
      toast.error(t('Merchant ID is required'))
      return
    }

    if (!waffoPancakeSelection.storeID || !waffoPancakeSelection.productID) {
      toast.error(t('Pick or create both a store and a product before saving.'))
      return
    }

    try {
      const body = await saveWaffoPancakeConfig({
        merchantID: sanitized.WaffoPancakeMerchantID,
        // 私钥未修改（展示态掩码串）时传空，让后端回落到已保存凭据；
        // 否则等于把掩码串当新密钥去校验，必然失败。
        privateKey: isMaskedSecret(sanitized.WaffoPancakePrivateKey)
          ? ''
          : sanitized.WaffoPancakePrivateKey,
        returnURL: sanitized.WaffoPancakeReturnURL,
        storeID: waffoPancakeSelection.storeID,
        productID: waffoPancakeSelection.productID,
      })

      if (
        body?.message === 'success' &&
        typeof body.data === 'object' &&
        body.data
      ) {
        const saved = body.data as { product_id: string; store_id: string }
        const savedBinding = {
          storeID: saved.store_id,
          productID: saved.product_id,
        }
        setWaffoPancakeSavedBinding(savedBinding)
        setWaffoPancakeSelection(savedBinding)
        queryClient.invalidateQueries({ queryKey: ['system-options'] })
        toast.success(t('Waffo Pancake settings saved'))
        return
      }

      const reason = typeof body?.data === 'string' ? body.data : undefined
      handleServerError(body, undefined, {
        title: reason
          ? `${t('Waffo Pancake save failed')}: ${reason}`
          : t('Waffo Pancake save failed'),
      })
    } catch (error) {
      handleServerError(
        error,
        `${t('Waffo Pancake save failed')}: ${
          error instanceof Error ? error.message : String(error)
        }`
      )
    }
  }

  useAutoSave({ form, onSubmit, mode: 'explicit' })

  const currentFormValues = useWatch({
    control: form.control,
    compute: (values) => values,
  })
  const epaySignType = useWatch({
    control: form.control,
    name: 'EpaySignType',
  })
  const waffoValues: WaffoSettingsValues = {
    WaffoEnabled: currentFormValues.WaffoEnabled,
    WaffoApiKey: currentFormValues.WaffoApiKey,
    WaffoPrivateKey: currentFormValues.WaffoPrivateKey,
    WaffoPublicCert: currentFormValues.WaffoPublicCert,
    WaffoSandboxPublicCert: currentFormValues.WaffoSandboxPublicCert,
    WaffoSandboxApiKey: currentFormValues.WaffoSandboxApiKey,
    WaffoSandboxPrivateKey: currentFormValues.WaffoSandboxPrivateKey,
    WaffoSandbox: currentFormValues.WaffoSandbox,
    WaffoMerchantId: currentFormValues.WaffoMerchantId,
    WaffoCurrency: currentFormValues.WaffoCurrency,
    WaffoUnitPrice: currentFormValues.WaffoUnitPrice,
    WaffoMinTopUp: currentFormValues.WaffoMinTopUp,
    WaffoNotifyUrl: currentFormValues.WaffoNotifyUrl,
    WaffoReturnUrl: currentFormValues.WaffoReturnUrl,
    WaffoPayMethods: JSON.stringify(waffoPayMethods),
  }
  const waffoPancakeValues: WaffoPancakeSettingsValues = {
    WaffoPancakeMerchantID: currentFormValues.WaffoPancakeMerchantID,
    WaffoPancakePrivateKey: currentFormValues.WaffoPancakePrivateKey,
    WaffoPancakeReturnURL: currentFormValues.WaffoPancakeReturnURL,
    WaffoPancakeEnabled: currentFormValues.WaffoPancakeEnabled,
  }

  return (
    <SettingsSection title={t('Payment Gateway')}>
      {!complianceConfirmed ? (
        <Alert variant='destructive' className='mb-6'>
          <ShieldAlert className='h-4.5 w-4.5' />
          <AlertTitle>{t('Compliance confirmation required')}</AlertTitle>
          <AlertDescription>
            <div className='space-y-3'>
              <p>
                {t(
                  'Payment, redemption codes, subscription plans, and invitation rewards are locked until the root administrator confirms the compliance terms.'
                )}
              </p>
              <ol className='list-decimal space-y-1 pl-5'>
                {complianceStatements.map((statement) => (
                  <li key={statement}>{statement}</li>
                ))}
              </ol>
            </div>
          </AlertDescription>
          <AlertAction>
            <Button
              type='button'
              size='sm'
              variant='destructive'
              onClick={() => setShowComplianceDialog(true)}
            >
              {t('Confirm compliance')}
            </Button>
          </AlertAction>
        </Alert>
      ) : (
        <Alert className='mb-6'>
          <AlertTitle>{t('Compliance confirmed')}</AlertTitle>
          <AlertDescription>
            {t('Confirmed at {{time}} by user #{{userId}}', {
              time: complianceDefaults.confirmedAt
                ? new Date(
                    complianceDefaults.confirmedAt * 1000
                  ).toLocaleString()
                : '-',
              userId: complianceDefaults.confirmedBy
                ? formatUserId(complianceDefaults.confirmedBy)
                : '-',
            })}
          </AlertDescription>
        </Alert>
      )}

      <RiskAcknowledgementDialog
        open={showComplianceDialog}
        onOpenChange={setShowComplianceDialog}
        title={t('Confirm compliance terms')}
        description={t(
          'This confirmation unlocks payment, redemption code, subscription plan, and invitation reward features. Please read the statements carefully.'
        )}
        items={complianceStatements}
        requiredText={complianceRequiredText}
        requiredTextParts={complianceRequiredTextParts}
        inputPrompt={t('Please type the following text to confirm:')}
        inputPlaceholder={t('Type the confirmation text here')}
        mismatchHint={t('The entered text does not match the required text.')}
        confirmText={t('Confirm and enable')}
        isLoading={confirmComplianceMutation.isPending}
        onConfirm={() => confirmComplianceMutation.mutate()}
      />

      <Form {...form}>
        <SettingsForm
          onSubmit={form.handleSubmit(onSubmit)}
          className={cn(
            'gap-y-8',
            !complianceConfirmed && 'pointer-events-none opacity-40'
          )}
          data-no-autosubmit='true'
        >
          <SettingsPageFormActions
            onSave={form.handleSubmit(onSubmit)}
            isSaving={updateOption.isPending || isSubmitting}
            saveLabel='Save all settings'
          />
          <Tabs defaultValue='general' className='min-w-0'>
            <div className='overflow-x-auto pb-1'>
              <TabsList className='grid min-w-[64rem] grid-cols-8'>
                <TabsTrigger value='general'>{t('General')}</TabsTrigger>
                <TabsTrigger value='alipay'>{t('Alipay')}</TabsTrigger>
                <TabsTrigger value='wechat'>{t('WeChat Pay')}</TabsTrigger>
                <TabsTrigger value='epay'>Epay</TabsTrigger>
                <TabsTrigger value='stripe'>{t('Stripe')}</TabsTrigger>
                <TabsTrigger value='creem'>Creem</TabsTrigger>
                <TabsTrigger value='waffo'>Waffo</TabsTrigger>
                <TabsTrigger value='waffo-pancake'>Waffo Pancake</TabsTrigger>
              </TabsList>
            </div>

            <TabsContent value='general' className={paymentTabContentClassName}>
              <div className='space-y-4'>
                <div>
                  <h3 className='text-lg font-semibold'>
                    {t('General Settings')}
                  </h3>
                  <p className='text-muted-foreground text-sm'>
                    {t('Shared configuration for all payment gateways')}
                  </p>
                </div>

                <div className='flex flex-col gap-6'>
                  <FormField
                    control={form.control}
                    name='Price'
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>
                          {t('Price (local currency / USD)')}
                        </FormLabel>
                        <FormControl>
                          <Input
                            autoComplete='off'
                            placeholder='1.00'
                            type='number'
                            step='0.01'
                            min={0}
                            {...safeNumberFieldProps(field)}
                            disabled
                          />
                        </FormControl>
                        <FormDescription>
                          {t(
                            'Charged for each 1 USD of balance. Derived automatically as the exchange rate {{adjustment}} and refreshed every 10 minutes, so this field is read-only. Applies to every payment method that settles in CNY (Alipay, WeChat Pay, Epay).',
                            { adjustment: formatPriceAdjustment(0.2) }
                          )}
                        </FormDescription>
                        <FormMessage />
                      </FormItem>
                    )}
                  />

                  <FormField
                    control={form.control}
                    name='MinTopUp'
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>{t('Minimum top-up (USD)')}</FormLabel>
                        <FormControl>
                          <Input
                            autoComplete='off'
                            placeholder='1'
                            type='number'
                            step='0.01'
                            min={0}
                            {...safeNumberFieldProps(field)}
                          />
                        </FormControl>
                        <FormDescription>
                          {t(
                            'Smallest USD amount users can recharge. Applies to every payment method (Alipay, WeChat Pay, Epay).'
                          )}
                        </FormDescription>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                </div>

                <FormField
                  control={form.control}
                  name='PaymentSiteAddress'
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>{t('Payment site address')}</FormLabel>
                      <FormControl>
                        <Input
                          autoComplete='off'
                          placeholder={t('https://gateway.example.com')}
                          mono
                          {...field}
                          onChange={(event) =>
                            field.onChange(event.target.value)
                          }
                        />
                      </FormControl>
                      <FormDescription>
                        {t(
                          'Fallback site origin for payment flows that do not take the browser origin. Alipay return_url follows the current site origin, so this field does not move Alipay returns here. Mainland gateways still require a filed domain for the payment website: use https://uter.cc, not https://uter.ai.'
                        )}
                      </FormDescription>
                      <FormMessage />
                    </FormItem>
                  )}
                />

                <FormField
                  control={form.control}
                  name='CustomCallbackAddress'
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>{t('Async callback address')}</FormLabel>
                      <FormControl>
                        <Input
                          mono
                          autoComplete='off'
                          placeholder={t('https://api.example.com')}
                          {...field}
                          onChange={(event) =>
                            field.onChange(event.target.value)
                          }
                        />
                      </FormControl>
                      <FormDescription>
                        {t(
                          'Public origin shared by all asynchronous payment callbacks (Alipay, WeChat Pay, Epay and others). Enter only the origin, for example https://api.example.com, with no path. Leave blank to use the server address; the address must be publicly reachable by the payment providers.'
                        )}
                      </FormDescription>
                      {callbackAddressWarningText(
                        callbackAddressWarning(field.value)
                      ) && (
                        <Alert variant='destructive'>
                          <AlertTitle>
                            {t('Callback address warning')}
                          </AlertTitle>
                          <AlertDescription>
                            {t(
                              callbackAddressWarningText(
                                callbackAddressWarning(field.value)
                              ) as string
                            )}
                          </AlertDescription>
                        </Alert>
                      )}
                      <FormMessage />
                    </FormItem>
                  )}
                />

                <FormField
                  control={form.control}
                  name='OrderTitlePrefix'
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>{t('Order title prefix')}</FormLabel>
                      <FormControl>
                        <Input
                          autoComplete='off'
                          placeholder='Uter.ai 优特智能'
                          maxLength={ORDER_TITLE_PREFIX_MAX_LENGTH}
                          {...field}
                          onChange={(event) =>
                            field.onChange(event.target.value)
                          }
                        />
                      </FormControl>
                      <FormDescription>
                        {t(
                          'Brand prefix of the Alipay / WeChat Pay order title, which reads <prefix> 充值 68.80 元. Leave blank to use the default brand name. Max {{max}} characters: WeChat Pay limits the whole title to 127 and Alipay rejects / = & and similar characters.',
                          { max: ORDER_TITLE_PREFIX_MAX_LENGTH }
                        )}
                      </FormDescription>
                      <FormMessage />
                    </FormItem>
                  )}
                />

                <FormField
                  control={form.control}
                  name='PayMethods'
                  render={({ field }) => (
                    <FormItem>
                      <div className='mb-2 flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between'>
                        <FormLabel>{t('Payment methods')}</FormLabel>
                        <Button
                          type='button'
                          variant='outline'
                          size='sm'
                          onClick={() =>
                            setPayMethodsVisualMode(!payMethodsVisualMode)
                          }
                          className='w-full sm:w-auto'
                        >
                          {payMethodsVisualMode ? (
                            <>
                              <Code2 className='mr-2 size-4.5' />
                              {t('JSON Editor')}
                            </>
                          ) : (
                            <>
                              <Eye className='mr-2 size-4.5' />
                              {t('Visual Editor')}
                            </>
                          )}
                        </Button>
                      </div>
                      <FormControl>
                        {payMethodsVisualMode ? (
                          <PaymentMethodsVisualEditor
                            value={field.value}
                            onChange={field.onChange}
                          />
                        ) : (
                          <JsonCodeEditor
                            value={field.value}
                            onChange={field.onChange}
                            name={field.name}
                            onBlur={field.onBlur}
                            textareaRef={field.ref}
                            placeholder={t(
                              '[{"name":"支付宝","type":"alipay","icon":"SiAlipay"}]'
                            )}
                            heightClassName='h-40 min-h-40 max-h-40'
                            aria-invalid={Boolean(
                              form.formState.errors.PayMethods
                            )}
                          />
                        )}
                      </FormControl>
                      <FormDescription>
                        {t(
                          'Configured as PayMethods JSON. The type value decides which payment flow is used: stripe for Stripe, waffo_pancake for Waffo Pancake, and other values are sent to Epay as the type parameter.'
                        )}
                      </FormDescription>
                      <FormMessage />
                    </FormItem>
                  )}
                />

                <div className='flex flex-col gap-6'>
                  <FormField
                    control={form.control}
                    name='AmountOptions'
                    render={({ field }) => (
                      <FormItem>
                        <div className='mb-2 flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between'>
                          <FormLabel>{t('Top-up amount options')}</FormLabel>
                          <Button
                            type='button'
                            variant='outline'
                            size='sm'
                            onClick={() =>
                              setAmountOptionsVisualMode(
                                !amountOptionsVisualMode
                              )
                            }
                            className='w-full sm:w-auto'
                          >
                            {amountOptionsVisualMode ? (
                              <>
                                <Code2 className='mr-2 size-4.5' />
                                {t('JSON Editor')}
                              </>
                            ) : (
                              <>
                                <Eye className='mr-2 size-4.5' />
                                {t('Visual Editor')}
                              </>
                            )}
                          </Button>
                        </div>
                        <FormControl>
                          {amountOptionsVisualMode ? (
                            <AmountOptionsVisualEditor
                              value={field.value}
                              onChange={field.onChange}
                            />
                          ) : (
                            <JsonCodeEditor
                              value={field.value}
                              onChange={field.onChange}
                              name={field.name}
                              onBlur={field.onBlur}
                              textareaRef={field.ref}
                              placeholder='[10, 20, 50, 100]'
                              heightClassName='h-40 min-h-40 max-h-40'
                              aria-invalid={Boolean(
                                form.formState.errors.AmountOptions
                              )}
                            />
                          )}
                        </FormControl>
                        <FormDescription>
                          {t('Preset recharge amounts (JSON array)')}
                        </FormDescription>
                        <FormMessage />
                      </FormItem>
                    )}
                  />

                  <FormField
                    control={form.control}
                    name='AmountDiscount'
                    render={({ field }) => (
                      <FormItem>
                        <div className='mb-2 flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between'>
                          <FormLabel>{t('Amount discount')}</FormLabel>
                          <Button
                            type='button'
                            variant='outline'
                            size='sm'
                            onClick={() =>
                              setAmountDiscountVisualMode(
                                !amountDiscountVisualMode
                              )
                            }
                            className='w-full sm:w-auto'
                          >
                            {amountDiscountVisualMode ? (
                              <>
                                <Code2 className='mr-2 size-4.5' />
                                {t('JSON Editor')}
                              </>
                            ) : (
                              <>
                                <Eye className='mr-2 size-4.5' />
                                {t('Visual Editor')}
                              </>
                            )}
                          </Button>
                        </div>
                        <FormControl>
                          {amountDiscountVisualMode ? (
                            <AmountDiscountVisualEditor
                              value={field.value}
                              onChange={field.onChange}
                            />
                          ) : (
                            <JsonCodeEditor
                              value={field.value}
                              onChange={field.onChange}
                              name={field.name}
                              onBlur={field.onBlur}
                              textareaRef={field.ref}
                              placeholder='{"100":0.95,"200":0.9}'
                              heightClassName='h-40 min-h-40 max-h-40'
                              aria-invalid={Boolean(
                                form.formState.errors.AmountDiscount
                              )}
                            />
                          )}
                        </FormControl>
                        <FormDescription>
                          {t('Discount map by recharge amount (JSON object)')}
                        </FormDescription>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                </div>
              </div>
            </TabsContent>

            <TabsContent value='alipay' className={paymentTabContentClassName}>
              <AlipaySettingsSection />
            </TabsContent>

            <TabsContent value='wechat' className={paymentTabContentClassName}>
              <WechatPaySettingsSection />
            </TabsContent>

            <TabsContent value='epay' className={paymentTabContentClassName}>
              <div className='space-y-4'>
                <div>
                  <h3 className='text-lg font-semibold'>{t('Epay Gateway')}</h3>
                  <p className='text-muted-foreground text-sm'>
                    {t('Configuration for Epay payment integration')}
                  </p>
                </div>

                <Alert>
                  <ShieldAlert className='h-4.5 w-4.5' />
                  <AlertTitle>{t('Epay safety reminder')}</AlertTitle>
                  <AlertDescription>
                    {t(
                      'Epay is a payment protocol, not a specific official website. Verify the provider yourself and do not trust random third-party Epay deployments.'
                    )}
                  </AlertDescription>
                </Alert>

                <div className='flex flex-col gap-6'>
                  <FormField
                    control={form.control}
                    name='PayAddress'
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>{t('Epay endpoint')}</FormLabel>
                        <FormControl>
                          <Input
                            autoComplete='off'
                            placeholder={t('https://pay.example.com')}
                            mono
                            {...field}
                            onChange={(event) =>
                              field.onChange(event.target.value)
                            }
                          />
                        </FormControl>
                        <FormDescription>
                          {t('Base address provided by your Epay service')}
                        </FormDescription>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                </div>

                <div className='flex flex-col gap-6'>
                  <FormField
                    control={form.control}
                    name='EpaySignType'
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>{t('Epay signature type')}</FormLabel>
                        <Select
                          items={[
                            { value: 'MD5', label: 'MD5' },
                            { value: 'RSA', label: 'RSA' },
                          ]}
                          onValueChange={field.onChange}
                          value={field.value}
                        >
                          <FormControl>
                            <SelectTrigger>
                              <SelectValue />
                            </SelectTrigger>
                          </FormControl>
                          <SelectContent alignItemWithTrigger={false}>
                            <SelectGroup>
                              <SelectItem value='MD5'>MD5</SelectItem>
                              <SelectItem value='RSA'>RSA</SelectItem>
                            </SelectGroup>
                          </SelectContent>
                        </Select>
                        <FormDescription>
                          {t(
                            'MD5 uses the secret key. RSA signs requests with the merchant private key and verifies callbacks with the platform public key.'
                          )}
                        </FormDescription>
                        <FormMessage />
                      </FormItem>
                    )}
                  />

                  {epaySignType === 'RSA' && (
                    <>
                      <FormField
                        control={form.control}
                        name='EpayMerchantPrivateKey'
                        render={({ field }) => (
                          <FormItem>
                            <FormLabel>
                              {t('Epay merchant private key')}
                            </FormLabel>
                            <FormControl>
                              <SecretInput
                                optionKey='payment_setting.epay_merchant_private_key'
                                value={field.value ?? ''}
                                onChange={field.onChange}
                                placeholder={t('Enter new key to update')}
                              />
                            </FormControl>
                            <FormDescription>
                              {t(
                                'PEM private key used to sign Epay requests. Leave blank unless rotating the key.'
                              )}
                            </FormDescription>
                            <FormMessage />
                          </FormItem>
                        )}
                      />
                      <FormField
                        control={form.control}
                        name='EpayPlatformPublicKey'
                        render={({ field }) => (
                          <FormItem>
                            <FormLabel>
                              {t('Epay platform public key')}
                            </FormLabel>
                            <FormControl>
                              <Textarea
                                className='min-h-28 font-mono text-sm'
                                {...field}
                              />
                            </FormControl>
                            <FormDescription>
                              {t(
                                'PEM public key supplied by the Epay platform, used to verify callbacks.'
                              )}
                            </FormDescription>
                            <FormMessage />
                          </FormItem>
                        )}
                      />
                    </>
                  )}

                  <FormField
                    control={form.control}
                    name='EpayId'
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>{t('Epay merchant ID')}</FormLabel>
                        <FormControl>
                          <Input
                            placeholder='10001'
                            autoComplete='off'
                            {...field}
                            onChange={(event) =>
                              field.onChange(event.target.value)
                            }
                          />
                        </FormControl>
                        <FormMessage />
                      </FormItem>
                    )}
                  />

                  <FormField
                    control={form.control}
                    name='EpayKey'
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>{t('Epay secret key')}</FormLabel>
                        <FormControl>
                          <SecretInput
                            optionKey='EpayKey'
                            value={field.value ?? ''}
                            onChange={field.onChange}
                            placeholder={t('Enter new key to update')}
                          />
                        </FormControl>
                        <FormDescription>
                          {t('Leave blank unless rotating the secret')}
                        </FormDescription>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                </div>
              </div>
            </TabsContent>

            <TabsContent value='stripe' className={paymentTabContentClassName}>
              <div className='space-y-4'>
                <div>
                  <h3 className='text-lg font-semibold'>
                    {t('Stripe Gateway')}
                  </h3>
                  <p className='text-muted-foreground text-sm'>
                    {t('Configuration for Stripe payment integration')}
                  </p>
                </div>

                <div className='bg-info-soft text-info-soft-foreground dark:bg-info-soft dark:text-info-soft-foreground rounded-md p-4 text-sm'>
                  <p className='mb-2 font-medium'>
                    {t('Webhook Configuration:')}
                  </p>
                  <ul className='list-inside list-disc space-y-1'>
                    <li>
                      {t('Webhook URL:')}{' '}
                      <code className='text-mono bg-info-soft dark:bg-info-soft rounded px-1 py-0.5 font-mono'>
                        {'<ServerAddress>/api/stripe/webhook'}
                      </code>
                    </li>
                    <li>
                      {t('Required events:')}{' '}
                      <code className='text-mono bg-info-soft dark:bg-info-soft rounded px-1 py-0.5 font-mono'>
                        {t('checkout.session.completed')}
                      </code>{' '}
                      {t('and')}{' '}
                      <code className='text-mono bg-info-soft dark:bg-info-soft rounded px-1 py-0.5 font-mono'>
                        {t('checkout.session.expired')}
                      </code>
                    </li>
                    <li>
                      {t('Configure at:')}{' '}
                      <a
                        href='https://dashboard.stripe.com/developers'
                        target='_blank'
                        rel='noreferrer'
                        className='hover:no-underline'
                      >
                        {t('Stripe Dashboard')}
                      </a>
                    </li>
                  </ul>
                </div>

                <div className='flex flex-col gap-6'>
                  <FormField
                    control={form.control}
                    name='StripeApiSecret'
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>{t('API secret')}</FormLabel>
                        <FormControl>
                          <SecretInput
                            optionKey='StripeApiSecret'
                            value={field.value ?? ''}
                            onChange={field.onChange}
                            placeholder={t('sk_xxx or rk_xxx')}
                          />
                        </FormControl>
                        <FormDescription>
                          {t('Stripe API key (leave blank unless updating)')}
                        </FormDescription>
                        <FormMessage />
                      </FormItem>
                    )}
                  />

                  <FormField
                    control={form.control}
                    name='StripeWebhookSecret'
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>{t('Webhook secret')}</FormLabel>
                        <FormControl>
                          <SecretInput
                            optionKey='StripeWebhookSecret'
                            value={field.value ?? ''}
                            onChange={field.onChange}
                            placeholder={t('whsec_xxx')}
                          />
                        </FormControl>
                        <FormDescription>
                          {t(
                            'Webhook signing secret (leave blank unless updating)'
                          )}
                        </FormDescription>
                        <FormMessage />
                      </FormItem>
                    )}
                  />

                  <FormField
                    control={form.control}
                    name='StripePriceId'
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>{t('Price ID')}</FormLabel>
                        <FormControl>
                          <Input
                            autoComplete='off'
                            placeholder={t('price_xxx')}
                            {...field}
                            onChange={(event) =>
                              field.onChange(event.target.value)
                            }
                          />
                        </FormControl>
                        <FormDescription>
                          {t('Stripe product price ID')}
                        </FormDescription>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                </div>

                <div className='flex flex-col gap-6'>
                  <FormField
                    control={form.control}
                    name='StripeUnitPrice'
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>
                          {t('Unit price (local currency / USD)')}
                        </FormLabel>
                        <FormControl>
                          <Input
                            autoComplete='off'
                            placeholder='1.00'
                            type='number'
                            step='0.01'
                            min={0}
                            {...safeNumberFieldProps(field)}
                          />
                        </FormControl>
                        <FormDescription>
                          {t('e.g., 8 means 8 local currency per USD')}
                        </FormDescription>
                        <FormMessage />
                      </FormItem>
                    )}
                  />

                  <FormField
                    control={form.control}
                    name='StripeMinTopUp'
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>{t('Minimum top-up (USD)')}</FormLabel>
                        <FormControl>
                          <Input
                            autoComplete='off'
                            placeholder='1'
                            type='number'
                            step='0.01'
                            min={0}
                            {...safeNumberFieldProps(field)}
                          />
                        </FormControl>
                        <FormDescription>
                          {t('Minimum recharge amount in USD')}
                        </FormDescription>
                        <FormMessage />
                      </FormItem>
                    )}
                  />

                  <FormField
                    control={form.control}
                    name='StripePromotionCodesEnabled'
                    render={({ field }) => (
                      <SettingsSwitchItem>
                        <SettingsSwitchContent>
                          <FormLabel>{t('Promotion codes')}</FormLabel>
                          <FormDescription>
                            {t('Allow users to enter promo codes')}
                          </FormDescription>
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
                </div>
              </div>
            </TabsContent>

            <TabsContent value='creem' className={paymentTabContentClassName}>
              <div className='space-y-4'>
                <div>
                  <h3 className='text-lg font-semibold'>
                    {t('Creem Gateway')}
                  </h3>
                  <p className='text-muted-foreground text-sm'>
                    {t('Configuration for Creem payment integration')}
                  </p>
                </div>

                <div className='bg-info-soft text-info-soft-foreground dark:bg-info-soft dark:text-info-soft-foreground rounded-md p-4 text-sm'>
                  <p className='mb-2 font-medium'>
                    {t('Webhook Configuration:')}
                  </p>
                  <ul className='list-inside list-disc space-y-1'>
                    <li>
                      {t('Webhook URL:')}{' '}
                      <code className='text-mono bg-info-soft dark:bg-info-soft rounded px-1 py-0.5 font-mono'>
                        {'<ServerAddress>/api/creem/webhook'}
                      </code>
                    </li>
                    <li>{t('Configure in your Creem dashboard')}</li>
                  </ul>
                </div>

                <div className='flex flex-col gap-6'>
                  <FormField
                    control={form.control}
                    name='CreemApiKey'
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>{t('API Key')}</FormLabel>
                        <FormControl>
                          <SecretInput
                            optionKey='CreemApiKey'
                            value={field.value ?? ''}
                            onChange={field.onChange}
                            placeholder={t('Enter Creem API key')}
                          />
                        </FormControl>
                        <FormDescription>
                          {t('Creem API key (leave blank unless updating)')}
                        </FormDescription>
                        <FormMessage />
                      </FormItem>
                    )}
                  />

                  <FormField
                    control={form.control}
                    name='CreemWebhookSecret'
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>{t('Webhook Secret')}</FormLabel>
                        <FormControl>
                          <SecretInput
                            optionKey='CreemWebhookSecret'
                            value={field.value ?? ''}
                            onChange={field.onChange}
                            placeholder={t('Enter webhook secret')}
                          />
                        </FormControl>
                        <FormDescription>
                          {t(
                            'Webhook signing secret (leave blank unless updating)'
                          )}
                        </FormDescription>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                </div>

                <FormField
                  control={form.control}
                  name='CreemTestMode'
                  render={({ field }) => (
                    <SettingsSwitchItem>
                      <SettingsSwitchContent>
                        <FormLabel>{t('Test Mode')}</FormLabel>
                        <FormDescription>
                          {t('Enable test mode for Creem payments')}
                        </FormDescription>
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

                <FormField
                  control={form.control}
                  name='CreemProducts'
                  render={({ field }) => (
                    <FormItem>
                      <div className='mb-2 flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between'>
                        <FormLabel>{t('Products')}</FormLabel>
                        <Button
                          type='button'
                          variant='outline'
                          size='sm'
                          onClick={() =>
                            setCreemProductsVisualMode(!creemProductsVisualMode)
                          }
                          className='w-full sm:w-auto'
                        >
                          {creemProductsVisualMode ? (
                            <>
                              <Code2 className='mr-2 size-4.5' />
                              {t('JSON Editor')}
                            </>
                          ) : (
                            <>
                              <Eye className='mr-2 size-4.5' />
                              {t('Visual Editor')}
                            </>
                          )}
                        </Button>
                      </div>
                      <FormControl>
                        {creemProductsVisualMode ? (
                          <CreemProductsVisualEditor
                            value={field.value}
                            onChange={field.onChange}
                          />
                        ) : (
                          <JsonCodeEditor
                            value={field.value}
                            onChange={field.onChange}
                            name={field.name}
                            onBlur={field.onBlur}
                            textareaRef={field.ref}
                            placeholder='[{"name":"Basic","productId":"prod_xxx","price":10,"quota":500000,"currency":"USD"}]'
                            heightClassName='h-40 min-h-40 max-h-40'
                            aria-invalid={Boolean(
                              form.formState.errors.CreemProducts
                            )}
                          />
                        )}
                      </FormControl>
                      <FormDescription>
                        {t('Configure Creem products. Provide a JSON array.')}
                      </FormDescription>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              </div>
            </TabsContent>

            <TabsContent
              value='waffo-pancake'
              className={paymentTabContentClassName}
            >
              <WaffoPancakeSettingsSection
                defaultValues={waffoPancakeDefaultValues}
                values={waffoPancakeValues}
                onValueChange={setWaffoPancakeValue}
                selectedBinding={waffoPancakeSelection}
                savedBinding={waffoPancakeSavedBinding}
                onSelectedBindingChange={setWaffoPancakeSelection}
              />
            </TabsContent>

            <TabsContent value='waffo' className={paymentTabContentClassName}>
              <WaffoSettingsSection
                values={waffoValues}
                onValueChange={setWaffoValue}
                payMethods={waffoPayMethods}
                onPayMethodsChange={setWaffoPayMethods}
              />
            </TabsContent>
          </Tabs>
        </SettingsForm>
      </Form>
    </SettingsSection>
  )
}
