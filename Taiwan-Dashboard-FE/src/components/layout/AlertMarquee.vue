<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useDisasterAlert } from '../../composables/useDisasterAlert'
import { useTyphoonAlert } from '../../composables/useTyphoonAlert'
import { useMediaQuery } from '../../composables/useMediaQuery'
import {
  alertKind,
  playEffect,
  primeSpeech,
  speak,
  spokenText,
  stopAll,
  unlockAudio,
} from '../../lib/alertSound'
import AlertDialog from './AlertDialog.vue'

// 重大警報跑馬燈。無障礙：可暫停（WCAG 2.2.2）、滑鼠移入或鍵盤聚焦時停住、
// 偏好減少動態時不捲動也不播進場動畫、螢幕閱讀器只在出現新警報時念一次，捲動用的複本不給輔助科技讀。
// 聲音：新警報出現時播對應災害的音效再朗讀內容，有靜音鈕可以隨時停掉（WCAG 1.4.2）。
const disaster = useDisasterAlert()
const typhoon = useTyphoonAlert()
const reduced = useMediaQuery('(prefers-reduced-motion: reduce)')

const items = computed(() => {
  const out: { text: string; to: string }[] = disaster.items.value.map((text) => ({
    text,
    to: '/alert',
  }))
  if (typhoon.active.value) {
    out.push({
      text: `${typhoon.title.value.replace(/專區$/, '')}｜${typhoon.detail.value}`,
      to: '/typhoon',
    })
  }
  return out
})
const key = computed(() => items.value.map((i) => i.text).join('\n'))

function readStore(store: 'local' | 'session', k: string): string | null {
  try {
    return (store === 'local' ? localStorage : sessionStorage).getItem(k)
  } catch {
    return null
  }
}
function writeStore(store: 'local' | 'session', k: string, v: string) {
  try {
    ;(store === 'local' ? localStorage : sessionStorage).setItem(k, v)
  } catch {}
}

const DISMISS_KEY = 'dashboardtw:alert-dismissed'
const dismissed = ref(readStore('session', DISMISS_KEY) ?? '')
// 新警報的全畫面提示，按「我知道了」關閉並停止聲音
const dialogItems = ref<{ text: string; to: string }[]>([])
function onDialogClose() {
  dialogItems.value = []
  stopAll()
}

function dismiss() {
  dialogItems.value = []
  dismissed.value = key.value
  writeStore('session', DISMISS_KEY, key.value)
  stopAll()
  document.querySelector<HTMLElement>('#main')?.focus()
}

const visible = computed(() => items.value.length > 0 && key.value !== dismissed.value)

// 跑馬燈出現時把高度加進 --header-h，側邊欄與地圖跟著平滑往下
watch(
  visible,
  (v) => {
    if (typeof document !== 'undefined')
      document.documentElement.classList.toggle('has-alert-bar', v)
    if (!v) stopAll() // 警報結束或被關掉時，聲音一起停
  },
  { immediate: true },
)

onBeforeUnmount(() => {
  document.documentElement.classList.remove('has-alert-bar')
})

const userPaused = ref(false)
const hover = ref(false)
const focused = ref(false)
const paused = computed(() => userPaused.value || hover.value || focused.value)

// 內容比畫面短時重複多份，前後接起來不會出現空白，捲動才不會斷
// 每秒約 60 像素，內容越長跑一圈越久
const list = ref<HTMLElement | null>(null)
const viewport = ref<HTMLElement | null>(null)
const duration = ref(20)
const reps = ref(1)
async function measure() {
  await nextTick()
  const w = list.value?.offsetWidth ?? 0
  const vw = viewport.value?.clientWidth ?? 0
  reps.value = w > 0 ? Math.max(1, Math.ceil(vw / w)) : 1
  duration.value = Math.max(12, Math.round((w * reps.value) / 60))
}
let resize: ResizeObserver | null = null
watch(viewport, (el) => {
  resize?.disconnect()
  if (el && typeof ResizeObserver !== 'undefined') {
    resize = new ResizeObserver(() => void measure())
    resize.observe(el)
  }
  void measure()
})
watch(key, measure)
onMounted(measure)
onBeforeUnmount(() => resize?.disconnect())

// ---------- 聲音 ----------
const SOUND_KEY = 'dashboardtw:alert-sound'
const SPOKEN_KEY = 'dashboardtw:alert-spoken'
const soundOn = ref(readStore('local', SOUND_KEY) !== 'off')
const spoken = new Set<string>((readStore('session', SPOKEN_KEY) ?? '').split('\n').filter(Boolean))
let pending: string[] = []

const sleep = (s: number) => new Promise((r) => setTimeout(r, s * 1000))

async function play(texts: string[]) {
  if (!texts.length || !soundOn.value) return
  if (!(await unlockAudio())) {
    pending = texts // 瀏覽器還不准出聲，等使用者第一次點擊或按鍵
    return
  }
  pending = []
  // 音效用最嚴重的一則：海嘯 > 強震 > 颱風 > 豪雨
  const order = ['tsunami', 'quake', 'typhoon', 'rain', 'other'] as const
  const kinds = texts.map(alertKind)
  const kind = order.find((k) => kinds.includes(k)) ?? 'other'
  await sleep(await playEffect(kind))
  if (!soundOn.value) return
  speak(texts.map(spokenText).join('。'))
}

const GESTURES = ['pointerdown', 'click', 'touchend', 'keydown'] as const
function onFirstGesture(e: Event) {
  if (e.type !== 'pointerdown') primeSpeech() // iPhone 只在完整點擊時准許語音，暖機成功一次後就不再做事
  void unlockAudio()
  if (pending.length) void play(pending)
}
onMounted(() => {
  for (const g of GESTURES) window.addEventListener(g, onFirstGesture, { passive: true })
})
onBeforeUnmount(() => {
  for (const g of GESTURES) window.removeEventListener(g, onFirstGesture)
  stopAll()
})

function toggleSound() {
  soundOn.value = !soundOn.value
  writeStore('local', SOUND_KEY, soundOn.value ? 'on' : 'off')
  if (soundOn.value) void play(items.value.map((i) => i.text))
  else {
    pending = []
    stopAll()
  }
}

// 新出現的警報：螢幕閱讀器念一次，一般使用者播音效與朗讀一次
const announce = ref('')
watch(
  items,
  (now) => {
    const fresh = now.filter((i) => !spoken.has(i.text)).map((i) => i.text)
    if (!fresh.length) return
    fresh.forEach((t) => spoken.add(t))
    writeStore('session', SPOKEN_KEY, [...spoken].join('\n'))
    announce.value = `重大警報：${fresh.join('。')}`
    if (visible.value) {
      dialogItems.value = now.filter((i) => fresh.includes(i.text))
      void play(fresh)
    }
  },
  { immediate: true },
)
</script>

<template>
  <AlertDialog :items="dialogItems" @close="onDialogClose" />
  <Transition :name="reduced ? '' : 'bar'" :duration="reduced ? 0 : 450" appear>
    <section v-if="visible" class="alert-bar" :class="{ still: reduced }" aria-label="重大警報">
      <RouterLink to="/alert" class="label">
        <span class="mi" aria-hidden="true">warning</span><span>重大警報</span>
      </RouterLink>
      <div
        ref="viewport"
        class="viewport"
        @mouseenter="hover = true"
        @mouseleave="hover = false"
        @focusin="focused = true"
        @focusout="focused = false"
      >
        <div
          class="track"
          :class="{ still: reduced, paused }"
          :style="{ animationDuration: `${duration}s` }"
        >
          <ul ref="list" class="items">
            <li v-for="i in items" :key="i.text">
              <RouterLink :to="i.to">{{ i.text }}</RouterLink>
            </li>
          </ul>
          <template v-if="!reduced">
            <ul v-for="n in reps * 2 - 1" :key="n" class="items" aria-hidden="true">
              <li v-for="i in items" :key="i.text">
                <RouterLink :to="i.to" tabindex="-1">{{ i.text }}</RouterLink>
              </li>
            </ul>
          </template>
        </div>
      </div>
      <button
        type="button"
        class="ctl"
        :aria-label="soundOn ? '關閉警報聲音' : '開啟警報聲音'"
        :title="soundOn ? '關閉警報聲音' : '開啟警報聲音'"
        @click="toggleSound"
      >
        <span class="mi" aria-hidden="true">{{ soundOn ? 'volume_up' : 'volume_off' }}</span>
      </button>
      <button
        v-if="!reduced"
        type="button"
        class="ctl"
        :aria-label="userPaused ? '繼續捲動' : '暫停捲動'"
        :title="userPaused ? '繼續捲動' : '暫停捲動'"
        @click="userPaused = !userPaused"
      >
        <span class="mi" aria-hidden="true">{{ userPaused ? 'play_arrow' : 'pause' }}</span>
      </button>
      <button type="button" class="ctl" aria-label="關閉警報跑馬燈" title="關閉" @click="dismiss">
        <span class="mi" aria-hidden="true">close</span>
      </button>
      <p class="visually-hidden" aria-live="polite">{{ announce }}</p>
    </section>
  </Transition>
</template>

<style scoped>
.alert-bar {
  position: sticky;
  top: var(--header-base-h);
  z-index: 49;
  display: flex;
  align-items: stretch;
  /* 高度跟著 --alert-bar-cur 從 0 長到 44px，下面的內容同步被往下壓 */
  height: var(--alert-bar-cur);
  overflow: hidden;
  background: var(--alert-bar-bg);
  color: #ffffff;
  font-weight: 700;
}

.alert-bar.still {
  height: var(--alert-bar-h);
}
.label {
  position: relative;
  z-index: 1;
  display: flex;
  flex-shrink: 0;
  align-items: center;
  gap: 0.3rem;
  padding: 0 0.9rem 0 0.75rem;
  font-weight: 700;
  color: #b00000;
  text-decoration: none;
  background: #ffffff;
}
.viewport {
  flex: 1;
  min-width: 0;
  overflow: hidden;
}
.track {
  display: flex;
  width: max-content;
  height: 100%;
  animation: marquee linear infinite;
}
.track.paused {
  animation-play-state: paused;
}
.items {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  gap: 3rem;
  margin: 0;
  padding: 0 3rem 0 1rem;
  list-style: none;
  white-space: nowrap;
}
.items a {
  color: inherit;
  text-decoration: none;
}
.items a:hover {
  text-decoration: underline;
}
.label:focus-visible {
  outline: 3px solid #b00000;
  outline-offset: -4px;
}
.items a:focus-visible,
.ctl:focus-visible {
  outline: 2px solid #ffffff;
  outline-offset: -3px;
}
.track.still {
  width: auto;
  animation: none;
}
.track.still .items,
.track.still li {
  overflow: hidden;
  text-overflow: ellipsis;
}
.track.still .items {
  padding-right: 1rem;
}
.ctl {
  flex-shrink: 0;
  width: 44px;
  border: 0;
  background: transparent;
  color: inherit;
  cursor: pointer;
}
.ctl:hover {
  background: rgb(0 0 0 / 22%);
}
@keyframes marquee {
  from {
    transform: translateX(0);
  }
  to {
    transform: translateX(-50%);
  }
}

/* 進場：整條往下展開，標籤從左側切入，跑馬燈文字隨後淡入 */
.bar-enter-active .label {
  animation: label-in 0.5s 0.15s cubic-bezier(0.2, 0.8, 0.2, 1) both;
}
.bar-enter-active .viewport,
.bar-enter-active .ctl {
  animation: fade-in 0.4s 0.45s ease-out both;
}
.bar-leave-active .label,
.bar-leave-active .viewport,
.bar-leave-active .ctl {
  transition: opacity 0.25s;
  opacity: 0;
}
@keyframes label-in {
  from {
    transform: translateX(-110%);
  }
  to {
    transform: translateX(0);
  }
}
@keyframes fade-in {
  from {
    opacity: 0;
    transform: translateY(6px);
  }
  to {
    opacity: 1;
    transform: none;
  }
}

@media (max-width: 40em) {
  .label span:last-child {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip: rect(0 0 0 0);
  }
}
</style>
