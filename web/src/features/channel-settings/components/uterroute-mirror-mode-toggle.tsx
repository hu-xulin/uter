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
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { Badge } from '@/components/ui/badge'
import { Label } from '@/components/ui/label'
import { Switch } from '@/components/ui/switch'
import { handleServerError } from '@/lib/handle-server-error'

import {
  getUterRouteMirrorMode,
  setUterRouteMirrorMode,
} from '../../system-settings/models/lib/bailian-v2-config-api'

export type UterRouteMirrorModeToggleProps = {
  /**
   * 编辑态传真实渠道 id：开关直接读写后端。
   * 创建态传 null：开关只暂存意图，由调用方在渠道创建成功后写入。
   */
  channelId: number | null
  checked: boolean
  onCheckedChange: (checked: boolean) => void
  disabled?: boolean
}

/**
 * Uter-Router 纯镜像模式开关（设计 §11.2 D1-D3），挂在创建渠道引导的
 * 「连接与模型」步骤、用户分组字段上方。
 *
 * 默认开启，运营可手工关闭：关闭必须显式落库，禁止 AI 自动改写此开关。
 * 编辑态有渠道 id 时即时写入；创建态没有渠道 id，只暂存意图，等创建
 * 成功后由调用方拿新 id 写入，避免把「暂存成功」误报成「已生效」。
 */
export function UterRouteMirrorModeToggle(
  props: UterRouteMirrorModeToggleProps
) {
  const { t } = useTranslation()
  const [loading, setLoading] = useState(false)

  // 编辑态：挂载时读取该渠道真实镜像状态，覆盖表单初始值。
  useEffect(() => {
    if (props.channelId == null) return
    let active = true
    // oxlint-disable-next-line react/set-state-in-effect -- 读取后端镜像状态是对外部系统的同步，读到后才更新本地开关
    setLoading(true)
    const load = async () => {
      try {
        const result = await getUterRouteMirrorMode(props.channelId as number)
        if (active && result.success) {
          props.onCheckedChange(result.mirror_mode === true)
        }
      } catch {
        // 读取失败保持当前值（默认开启），不擅自改写运营选择。
      } finally {
        if (active) setLoading(false)
      }
    }
    void load()
    return () => {
      active = false
    }
    // onCheckedChange 由调用方以稳定回调传入；只随 channelId 变化重读。
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [props.channelId])

  const handleCheckedChange = async (next: boolean) => {
    // 创建态：渠道还没建，只暂存意图，由提交管线写入。
    if (props.channelId == null) {
      props.onCheckedChange(next)
      return
    }
    setLoading(true)
    try {
      const result = await setUterRouteMirrorMode(props.channelId, next)
      if (!result.success) {
        toast.error(t(result.message || 'Uter-Router mirror: save failed'))
        return
      }
      props.onCheckedChange(result.mirror_mode === true)
    } catch (error) {
      handleServerError(error)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className='border-border/60 rounded-lg border p-4'>
      <div className='flex items-center justify-between gap-4'>
        <div className='min-w-0 space-y-0.5'>
          <div className='flex flex-wrap items-center gap-2'>
            <Label>{t('Uter-Router mirror mode')}</Label>
            <Badge variant={props.checked ? 'secondary' : 'outline'}>
              {props.checked
                ? t('Uter-Router mirror: on')
                : t('Uter-Router mirror: off')}
            </Badge>
          </div>
          <p className='text-muted-foreground text-sm'>
            {t('Uter-Router mirror: hint')}
          </p>
        </div>
        <Switch
          checked={props.checked}
          onCheckedChange={(value) => void handleCheckedChange(value)}
          disabled={props.disabled || loading}
          aria-label={t('Uter-Router mirror mode')}
        />
      </div>
    </div>
  )
}
