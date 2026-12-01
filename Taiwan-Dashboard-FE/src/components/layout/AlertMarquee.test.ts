// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { enableAutoUnmount, flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { computed, ref } from 'vue'
import AlertMarquee from './AlertMarquee.vue'
import { alertKind, spokenText } from '../../lib/alertSound'

const items = ref<string[]>([])
const reduced = ref(false)
const sound = vi.hoisted(() => ({
  unlock: vi.fn(async () => true),
  effect: vi.fn(() => 0),
  speak: vi.fn(),
  stop: vi.fn(),
}))

vi.mock('../../composables/useDisasterAlert', () => ({
  useDisasterAlert: () => ({ items, active: computed(() => items.value.length > 0) }),
}))
vi.mock('../../composables/useTyphoonAlert', () => ({
  useTyphoonAlert: () => ({ active: ref(false), title: ref(''), detail: ref('') }),
}))
vi.mock('../../composables/useMediaQuery', () => ({ useMediaQuery: () => reduced }))
vi.mock('../../lib/alertSound', async (orig) => ({
  ...(await orig<typeof import('../../lib/alertSound')>()),
  unlockAudio: sound.unlock,
  playEffect: sound.effect,
  speak: sound.speak,
  stopAll: sound.stop,
}))

enableAutoUnmount(afterEach)
const opts = { global: { stubs: { RouterLink: RouterLinkStub, transition: false } } }
const QUAKE = '強震｜11/28 14:05 花蓮縣近海 規模 6.2 最大震度 5強'

describe('AlertMarquee', () => {
  beforeEach(() => {
    items.value = [QUAKE]
    reduced.value = false
    sessionStorage.clear()
    localStorage.clear()
    vi.clearAllMocks()
  })

  it('沒有警報時不顯示', () => {
    items.value = []
    expect(mount(AlertMarquee, opts).find('.alert-bar').exists()).toBe(false)
  })

  it('可以暫停，捲動用的複本不給輔助科技讀', async () => {
    const w = mount(AlertMarquee, opts)
    expect(document.documentElement.classList.contains('has-alert-bar')).toBe(true)
    const lists = w.findAll('ul')
    expect(lists).toHaveLength(2)
    expect(lists[1]!.attributes('aria-hidden')).toBe('true')
    expect(lists[1]!.findComponent(RouterLinkStub).attributes('tabindex')).toBe('-1')
    await w.find('button[aria-label="暫停捲動"]').trigger('click')
    expect(w.find('.track').classes()).toContain('paused')
    expect(w.find('button[aria-label="繼續捲動"]').exists()).toBe(true)
    expect(w.find('[aria-live]').text()).toContain('重大警報：強震')
  })

  it('滑鼠移入或聚焦時停住', async () => {
    const w = mount(AlertMarquee, opts)
    await w.find('.viewport').trigger('focusin')
    expect(w.find('.track').classes()).toContain('paused')
  })

  it('偏好減少動態時不捲動也沒有暫停鈕', () => {
    reduced.value = true
    const w = mount(AlertMarquee, opts)
    expect(w.find('.track').classes()).toContain('still')
    expect(w.findAll('ul')).toHaveLength(1)
    expect(w.find('button[aria-label="暫停捲動"]').exists()).toBe(false)
  })

  it('新警報播音效再朗讀，同一則不重播', async () => {
    const w = mount(AlertMarquee, opts)
    await flushPromises()
    await new Promise((r) => setTimeout(r, 10))
    expect(sound.effect).toHaveBeenCalledWith('quake')
    expect(sound.speak).toHaveBeenCalledWith(expect.stringContaining('強震，11月28日14點5分'))
    w.unmount()
    vi.clearAllMocks()
    mount(AlertMarquee, opts)
    await flushPromises()
    expect(sound.effect).not.toHaveBeenCalled()
  })

  it('靜音鈕會停止聲音並記住設定', async () => {
    const w = mount(AlertMarquee, opts)
    await w.find('button[aria-label="關閉警報聲音"]').trigger('click')
    expect(sound.stop).toHaveBeenCalled()
    expect(localStorage.getItem('dashboardtw:alert-sound')).toBe('off')
    expect(w.find('button[aria-label="開啟警報聲音"]').exists()).toBe(true)
  })

  it('瀏覽器還不准出聲時，等第一次互動再播', async () => {
    sound.unlock.mockResolvedValueOnce(false)
    mount(AlertMarquee, opts)
    await flushPromises()
    expect(sound.effect).not.toHaveBeenCalled()
    window.dispatchEvent(new Event('pointerdown'))
    await flushPromises()
    expect(sound.effect).toHaveBeenCalledWith('quake')
  })

  it('關閉後同一組警報不再出現，有新警報會再出現', async () => {
    const w = mount(AlertMarquee, opts)
    await w.find('button[aria-label="關閉警報跑馬燈"]').trigger('click')
    expect(w.find('.alert-bar').exists()).toBe(false)
    expect(document.documentElement.classList.contains('has-alert-bar')).toBe(false)
    items.value = [...items.value, '海嘯警報｜11/28 14:10']
    await w.vm.$nextTick()
    expect(w.find('.alert-bar').exists()).toBe(true)
  })
})

describe('alertSound', () => {
  it('依警報判斷音效種類', () => {
    expect(alertKind(QUAKE)).toBe('quake')
    expect(alertKind('海嘯警報｜…')).toBe('tsunami')
    expect(alertKind('大豪雨特報｜臺北')).toBe('rain')
    expect(alertKind('康芮颱風｜海上陸上颱風警報')).toBe('typhoon')
    expect(alertKind('低溫特報｜紅色燈號')).toBe('other')
  })

  it('朗讀文字把日期時間轉成口語', () => {
    expect(spokenText('海嘯警報｜11/28 14:00 花蓮 規模 6.2')).toBe(
      '海嘯警報，11月28日14點 花蓮 規模6.2',
    )
  })
})
