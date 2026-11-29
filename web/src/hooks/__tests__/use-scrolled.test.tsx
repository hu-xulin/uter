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
import { act, renderHook } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { useScrolled } from '../use-scrolled'

function setWindowScrollY(value: number) {
  Object.defineProperty(window, 'scrollY', {
    configurable: true,
    writable: true,
    value,
  })
}

function dispatchWindowScroll() {
  act(() => {
    window.dispatchEvent(new Event('scroll'))
    // useScrolled 通过 requestAnimationFrame 提交滚动状态。
    vi.advanceTimersByTime(20)
  })
}

describe('useScrolled', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    vi.stubGlobal(
      'requestAnimationFrame',
      (callback: FrameRequestCallback) =>
        window.setTimeout(() => callback(performance.now()), 0) as number
    )
    vi.stubGlobal('cancelAnimationFrame', (handle: number) =>
      window.clearTimeout(handle)
    )
    setWindowScrollY(0)
  })

  afterEach(() => {
    vi.useRealTimers()
    vi.unstubAllGlobals()
  })

  it('仅在滚动位置越过阈值后返回 true', () => {
    const { result } = renderHook(() => useScrolled(8))

    expect(result.current).toBe(false)

    setWindowScrollY(9)
    dispatchWindowScroll()
    expect(result.current).toBe(true)
  })

  it('连续滚动但布尔结果不翻转时不触发额外渲染', () => {
    let renders = 0
    const { result } = renderHook(() => {
      renders += 1
      return useScrolled(8)
    })
    const afterMount = renders

    setWindowScrollY(50)
    dispatchWindowScroll()
    setWindowScrollY(120)
    dispatchWindowScroll()
    setWindowScrollY(300)
    dispatchWindowScroll()

    expect(result.current).toBe(true)
    // 挂载 + 一次阈值翻转，共两次渲染；后续同值滚动不应再提交 state。
    expect(renders).toBe(afterMount + 1)
  })

  it('滚动回到顶部后恢复为 false', () => {
    const { result } = renderHook(() => useScrolled(8))

    setWindowScrollY(100)
    dispatchWindowScroll()
    expect(result.current).toBe(true)

    setWindowScrollY(0)
    dispatchWindowScroll()
    expect(result.current).toBe(false)
  })
})
