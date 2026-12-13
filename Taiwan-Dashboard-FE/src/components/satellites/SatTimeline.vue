<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed } from 'vue'
import { RANGE_MIN, SPEEDS, fmt } from '../../lib/satView'

const props = defineProps<{
  clock: number
  now: number
  playing: boolean
  speed: number
  stalled: boolean
}>()
const emit = defineEmits<{
  toggle: []
  speed: [v: number]
  live: []
  seek: [minutes: number]
}>()

const offset = computed(() => Math.round((props.clock - props.now) / 60_000))
const live = computed(() => props.playing && props.speed === 1 && Math.abs(offset.value) < 1)
const dateLabel = computed(() =>
  fmt(props.clock, { year: 'numeric', month: 'long', day: 'numeric', weekday: 'short' }),
)
const timeLabel = computed(() =>
  fmt(props.clock, { hour: '2-digit', minute: '2-digit', second: '2-digit' }),
)
const offsetLabel = computed(() => {
  const m = Math.abs(offset.value)
  if (m < 1) return '現在'
  const h = Math.floor(m / 60)
  const text =
    h >= 24 ? `${Math.floor(h / 24)} 天 ${h % 24} 小時` : h ? `${h} 小時 ${m % 60} 分` : `${m} 分鐘`
  return offset.value > 0 ? `${text}後` : `${text}前`
})
const days = [-3, -2, -1, 0, 1, 2, 3]
const fill = computed(() => ((offset.value + RANGE_MIN) / (RANGE_MIN * 2)) * 100)

function onSeek(e: Event) {
  emit('seek', Number((e.target as HTMLInputElement).value))
}
</script>

<template>
  <section class="timeline" aria-label="時間">
    <div class="row">
      <button
        type="button"
        class="play"
        :aria-label="playing ? '暫停' : '播放'"
        :aria-pressed="!playing"
        @click="emit('toggle')"
      >
        <span class="mi" aria-hidden="true">{{ playing ? 'pause' : 'play_arrow' }}</span>
      </button>
      <div class="time" aria-live="off">
        <strong>{{ timeLabel }}</strong>
        <span>{{ dateLabel }}</span>
      </div>
      <span v-if="live" class="live">即時</span>
      <button v-else type="button" class="now" @click="emit('live')">
        <span class="mi" aria-hidden="true">restart_alt</span>回到現在
      </button>
      <span class="offset" aria-live="off">{{ live ? '臺灣時間' : offsetLabel }}</span>
      <span v-if="stalled && playing && speed > 1" class="busy" role="status">計算中</span>
      <div class="speeds" role="group" aria-label="播放速度">
        <button
          v-for="s in SPEEDS"
          :key="s"
          type="button"
          :aria-pressed="speed === s"
          @click="emit('speed', s)"
        >
          {{ s }}×
        </button>
      </div>
    </div>
    <div class="track" :style="{ '--fill': fill + '%' }">
      <label for="sat-time" class="visually-hidden">調整時間，往前或往後三天</label>
      <input
        id="sat-time"
        type="range"
        :min="-RANGE_MIN"
        :max="RANGE_MIN"
        step="1"
        :value="offset"
        :aria-valuetext="offsetLabel"
        @input="onSeek"
      />
      <div class="ticks" aria-hidden="true">
        <span v-for="d in days" :key="d" :class="{ zero: d === 0 }">{{
          d === 0 ? '今天' : d > 0 ? `+${d} 天` : `${d} 天`
        }}</span>
      </div>
    </div>
  </section>
</template>

<style scoped>
.timeline {
  padding: 0.7rem 1rem 0.55rem;
}
.row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.5rem 0.85rem;
}
.play {
  display: grid;
  flex-shrink: 0;
  place-items: center;
  width: 2.6rem;
  height: 2.6rem;
  border: 0;
  border-radius: 50%;
  background: linear-gradient(135deg, #22d3ee, #0891b2);
  box-shadow: 0 0 1.2rem rgba(34, 211, 238, 0.35);
  color: #021018;
  cursor: pointer;
}
.play .mi {
  font-size: 1.5rem;
}
.time {
  display: flex;
  flex-direction: column;
  line-height: 1.2;
  font-variant-numeric: tabular-nums;
}
.time strong {
  color: #f8fafc;
  font-size: 1.25rem;
  font-weight: 600;
  letter-spacing: 0.02em;
}
.time span {
  color: #94a3b8;
  font-size: 0.8125rem;
}
.live {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  padding: 0.1rem 0.55rem;
  border: 1px solid rgba(52, 211, 153, 0.4);
  border-radius: 999px;
  background: rgba(16, 185, 129, 0.12);
  color: #6ee7b7;
  font-size: 0.8125rem;
  font-weight: 600;
}
.live::before {
  content: '';
  width: 0.45em;
  height: 0.45em;
  border-radius: 50%;
  background: #34d399;
  box-shadow: 0 0 0.5em #34d399;
  animation: pulse 1.8s infinite;
}
@keyframes pulse {
  50% {
    opacity: 0.3;
  }
}
@media (prefers-reduced-motion: reduce) {
  .live::before {
    animation: none;
  }
}
.now {
  display: inline-flex;
  align-items: center;
  gap: 0.25rem;
  padding: 0.2rem 0.6rem;
  border: 1px solid rgba(34, 211, 238, 0.4);
  border-radius: 999px;
  background: rgba(34, 211, 238, 0.08);
  color: #a5f3fc;
  font: inherit;
  font-size: 0.8125rem;
  cursor: pointer;
}
.now .mi {
  font-size: 1rem;
}
.offset {
  color: #94a3b8;
  font-size: 0.8125rem;
  font-variant-numeric: tabular-nums;
}
.busy {
  color: #fbbf24;
  font-size: 0.75rem;
}
.speeds {
  display: flex;
  gap: 0.15rem;
  margin-left: auto;
  padding: 0.2rem;
  border: 1px solid rgba(148, 163, 184, 0.15);
  border-radius: 0.6rem;
  background: rgba(2, 6, 23, 0.5);
}
.speeds button {
  min-width: 2.9em;
  padding: 0.2rem 0.4rem;
  border: 0;
  border-radius: 0.4rem;
  background: transparent;
  color: #94a3b8;
  font: inherit;
  font-size: 0.8125rem;
  font-variant-numeric: tabular-nums;
  cursor: pointer;
}
.speeds button:hover {
  color: #e2e8f0;
}
.speeds button[aria-pressed='true'] {
  background: rgba(34, 211, 238, 0.18);
  color: #a5f3fc;
  font-weight: 600;
}
.track {
  margin-top: 0.55rem;
}
input[type='range'] {
  width: 100%;
  height: 1.2rem;
  margin: 0;
  background: transparent;
  appearance: none;
  cursor: pointer;
}
input[type='range']::-webkit-slider-runnable-track {
  height: 0.3rem;
  border-radius: 999px;
  background: linear-gradient(
    90deg,
    rgba(34, 211, 238, 0.7) var(--fill),
    rgba(148, 163, 184, 0.2) var(--fill)
  );
}
input[type='range']::-moz-range-track {
  height: 0.3rem;
  border-radius: 999px;
  background: linear-gradient(
    90deg,
    rgba(34, 211, 238, 0.7) var(--fill),
    rgba(148, 163, 184, 0.2) var(--fill)
  );
}
input[type='range']::-webkit-slider-thumb {
  width: 1rem;
  height: 1rem;
  margin-top: -0.35rem;
  border: 2px solid #ecfeff;
  border-radius: 50%;
  background: #06b6d4;
  box-shadow: 0 0 0.75rem rgba(34, 211, 238, 0.7);
  appearance: none;
}
input[type='range']::-moz-range-thumb {
  width: 0.8rem;
  height: 0.8rem;
  border: 2px solid #ecfeff;
  border-radius: 50%;
  background: #06b6d4;
}
input[type='range']:focus-visible {
  outline: 2px solid #67e8f9;
  outline-offset: 2px;
}
.ticks {
  display: flex;
  justify-content: space-between;
  margin-top: 0.15rem;
  color: #475569;
  font-size: 0.6875rem;
}
.ticks .zero {
  color: #94a3b8;
}
@media (max-width: 40em) {
  .timeline {
    padding: 0.6rem 0.75rem 0.45rem;
  }
  .time strong {
    font-size: 1.0625rem;
  }
  .offset {
    display: none;
  }
  .speeds {
    margin-left: 0;
  }
  .ticks span:nth-child(even) {
    visibility: hidden;
  }
}
</style>
