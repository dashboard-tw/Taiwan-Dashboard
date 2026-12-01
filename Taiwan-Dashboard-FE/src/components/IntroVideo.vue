<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { track } from '../lib/track'

const props = defineProps<{ place: string }>()

const VIDEO = 'RBH7fTgMCIU'
const YOUTUBE = 'https://www.youtube.com'
const frame = ref<HTMLIFrameElement | null>(null)
const src = computed(() => {
  const q = new URLSearchParams({ rel: '0', enablejsapi: '1' })
  if (typeof window !== 'undefined') q.set('origin', window.location.origin)
  return `${YOUTUBE}/embed/${VIDEO}?${q}`
})

function send(message: Record<string, unknown>) {
  frame.value?.contentWindow?.postMessage(JSON.stringify(message), YOUTUBE)
}

let counted = false

function onMessage(e: MessageEvent) {
  if (e.origin !== YOUTUBE || e.source !== frame.value?.contentWindow || typeof e.data !== 'string')
    return
  let data: { event?: string; info?: unknown }
  try {
    data = JSON.parse(e.data)
  } catch {
    return
  }
  ready = true
  const state =
    data.event === 'onStateChange'
      ? data.info
      : data.event === 'infoDelivery' && typeof data.info === 'object' && data.info
        ? (data.info as { playerState?: number }).playerState
        : undefined
  if (state === 1 && !counted) {
    counted = true
    track('intro_video_play', { video_id: VIDEO, video_place: props.place })
  }
}

let ready = false
let timer: ReturnType<typeof setInterval> | undefined

function listen() {
  let tries = 0
  clearInterval(timer)
  timer = setInterval(() => {
    if (ready || ++tries > 20) return clearInterval(timer)
    send({ event: 'listening', id: VIDEO, channel: 'widget' })
  }, 250)
}

onMounted(() => window.addEventListener('message', onMessage))
onBeforeUnmount(() => {
  clearInterval(timer)
  send({ event: 'command', func: 'pauseVideo', args: [] })
  window.removeEventListener('message', onMessage)
})
</script>

<template>
  <div class="intro-video">
    <div class="frame">
      <iframe
        ref="frame"
        :src="src"
        title="臺灣儀表板介紹影片"
        loading="lazy"
        allow="
          accelerometer;
          autoplay;
          clipboard-write;
          encrypted-media;
          gyroscope;
          picture-in-picture;
          web-share;
        "
        referrerpolicy="strict-origin-when-cross-origin"
        allowfullscreen
        @load="listen"
      ></iframe>
    </div>
    <details class="transcript">
      <summary>影片文字說明</summary>
      <p>影片沒有旁白，只有背景音樂。畫面上的內容如下。</p>
      <ol>
        <li>現在幾度？空氣好嗎？水庫還有水嗎？電夠用嗎？答案都在政府開放資料裡，只是不好找。</li>
        <li>現在幾度？最暖澎湖 21.1°，最冷新竹縣 13.6°。同一個早上，新竹縣比澎湖冷 7.5 度。</li>
        <li>空氣好嗎？最好基隆 41，最差嘉義縣 130。嘉義縣，長輩和小孩要小心。</li>
        <li>水庫還有水嗎？17 座水庫裡，14 座還有八成滿。</li>
        <li>電夠用嗎？昨天用電最多的時候，備用 19%。電還夠用。</li>
        <li>
          連這個都有：今天的航班 2,034 班、95 無鉛汽油 32.7 元、目前停水影響 47,898
          戶、這週類流感門診 78,626 人次、開放認養的動物 8,777 隻、近 30 天有感地震 31
          次、去年來台旅客 857.5 萬人次、全國人口 2,329.9 萬人。還有更多，等你來看。
        </li>
        <li>110 種資料，271 張圖表。</li>
        <li>
          想自己做？資料直接拿去用。免費註冊開放資料 API，每天 600
          次。不用註冊，貼上嵌入碼就有圖表。網站也是開源的。
        </li>
        <li>你家附近，一查就知道。</li>
        <li>
          雲際科技工作室社會公益專案。資料來自各機關公開的政府開放資料，經本站整理。片中取自 2026 年
          11 月 30 日真實數據。
        </li>
      </ol>
    </details>
  </div>
</template>

<style scoped>
.intro-video {
  max-width: 40em;
}
.frame {
  aspect-ratio: 16 / 9;
}
.frame iframe {
  width: 100%;
  height: 100%;
  border: 0;
  border-radius: 0.5rem;
}
.transcript {
  margin-top: 0.5rem;
  font-size: 0.875rem;
  line-height: 1.6;
}
.transcript summary {
  cursor: pointer;
  color: var(--text-secondary);
}
.transcript p,
.transcript ol {
  margin: 0.5rem 0 0;
}
.transcript ol {
  padding-left: 1.5em;
}
</style>
