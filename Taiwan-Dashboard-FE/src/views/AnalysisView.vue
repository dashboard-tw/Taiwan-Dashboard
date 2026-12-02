<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getComponentData, getComponents, peekComponents } from '../api/client'
import type { ByCountyItem, ComponentInfo } from '../api/types'
import { usePageTitle } from '../composables/usePageTitle'
import { ANALYSIS_PAIRS, findIndicator, groupedIndicators } from '../lib/analysisIndicators'
import {
  countPairs,
  linearFit,
  MIN_POINTS,
  niceScale,
  pearson,
  spearman,
  stepDecimals,
  strength,
  type Scale,
} from '../lib/correlation'
import { formatNumber } from '../lib/format'
import { useCatalog } from '../stores/catalog'

const props = defineProps<{ x: string; y: string }>()
const router = useRouter()
const route = useRoute()
const highlight = computed(() =>
  typeof route.query.highlight === 'string' && /^\d{5}$/.test(route.query.highlight)
    ? route.query.highlight
    : null,
)
const catalog = useCatalog()
void catalog.load()

const groups = groupedIndicators()
const xInd = computed(() => findIndicator(props.x))
const yInd = computed(() => findIndicator(props.y))
const unknown = computed(() => !xInd.value || !yInd.value)
const xName = computed(() => xInd.value?.name ?? '')
const yName = computed(() => yInd.value?.name ?? '')

usePageTitle(
  computed(() => (unknown.value ? '交叉分析' : `${xName.value}與${yName.value}交叉分析`)),
)

const info = ref<Map<string, ComponentInfo>>(
  new Map((peekComponents() ?? []).map((c) => [c.slug, c])),
)
const values = ref<Record<string, Map<string, number>>>({})
const failed = ref<Record<string, boolean>>({})
const pending = new Set<string>()

function load(slug: string) {
  if (!findIndicator(slug) || values.value[slug] || pending.has(slug)) return
  pending.add(slug)
  getComponentData(slug)
    .then((res) => {
      if (res.meta.data_shape !== 'by_county') throw new Error('shape')
      const m = new Map<string, number>()
      for (const r of res.data as ByCountyItem[]) {
        if (typeof r.data === 'number' && Number.isFinite(r.data)) m.set(r.county_code, r.data)
      }
      values.value = { ...values.value, [slug]: m }
      failed.value = { ...failed.value, [slug]: false }
    })
    .catch(() => {
      failed.value = { ...failed.value, [slug]: true }
    })
    .finally(() => pending.delete(slug))
}

function unit(slug: string) {
  return info.value.get(slug)?.unit ?? ''
}
function decimals(slug: string) {
  return info.value.get(slug)?.decimals ?? 0
}
function withUnit(v: number | null | undefined, slug: string) {
  const u = unit(slug)
  const n = formatNumber(v, decimals(slug))
  return u && v !== null && v !== undefined ? `${n} ${u}` : n
}

function go(x: string, y: string) {
  if (!x || !y) return
  void router.replace({
    path: `/analysis/${x}/${y}`,
    query: highlight.value ? { highlight: highlight.value } : {},
  })
}
function swap() {
  go(props.y, props.x)
}

const ready = computed(() => !!values.value[props.x] && !!values.value[props.y])
const loadFailed = computed(() => !!failed.value[props.x] || !!failed.value[props.y])

const rows = computed(() =>
  catalog.counties.map((c) => ({
    code: c.code,
    name: c.name,
    short: c.short_name || c.name,
    x: values.value[props.x]?.get(c.code) ?? null,
    y: values.value[props.y]?.get(c.code) ?? null,
  })),
)

const stats = computed(() => {
  if (!ready.value) return null
  const xs = rows.value.map((r) => r.x)
  const ys = rows.value.map((r) => r.y)
  return {
    n: countPairs(xs, ys),
    r: pearson(xs, ys),
    rho: spearman(xs, ys),
    fit: linearFit(xs, ys),
  }
})

const verdict = computed(() => {
  const s = stats.value
  if (!s) return null
  if (s.n < MIN_POINTS)
    return { label: '無法計算', sentence: `可以比較的縣市不到 ${MIN_POINTS} 個。` }
  if (s.r === null) return { label: '無法計算', sentence: '各縣市的數值沒有差異。' }
  const st = strength(s.r)
  if (st.level === '幾乎沒有關聯') {
    return { label: st.label, sentence: `看不出${xName.value}和${yName.value}有關係。` }
  }
  const trend =
    st.level === '弱'
      ? `${yName.value}稍微${st.positive ? '偏高' : '偏低'}`
      : `${yName.value}通常${st.positive ? '也比較高' : '比較低'}`
  return { label: st.label, sentence: `${xName.value}高的縣市，${trend}。` }
})

const skewed = computed(() => {
  const s = stats.value
  if (!s || s.r === null || s.rho === null || s.n < MIN_POINTS) return false
  return Math.abs(s.r - s.rho) >= 0.2
})

// 圖的尺寸
const box = ref<HTMLElement | null>(null)
const width = ref(640)
const height = computed(() => Math.round(Math.min(Math.max(width.value * 0.62, 280), 460)))
const narrow = computed(() => width.value < 480)
const margin = computed(() => ({ l: narrow.value ? 48 : 60, r: 28, t: 30, b: 50 }))
let observer: ResizeObserver | null = null

interface Plot {
  xSlug: string
  ySlug: string
  xs: Scale
  ys: Scale
  points: { code: string; name: string; short: string; x: number; y: number }[]
  fit: { slope: number; intercept: number } | null
}

const plot = computed<Plot | null>(() => {
  if (!ready.value) return null
  const points = rows.value.filter(
    (r): r is typeof r & { x: number; y: number } => r.x !== null && r.y !== null,
  )
  if (!points.length) return null
  const xv = points.map((p) => p.x)
  const yv = points.map((p) => p.y)
  return {
    xSlug: props.x,
    ySlug: props.y,
    xs: niceScale(Math.min(...xv), Math.max(...xv), narrow.value ? 4 : 6),
    ys: niceScale(Math.min(...yv), Math.max(...yv), 5),
    points,
    fit: stats.value?.fit ?? null,
  }
})

const shown = ref<Plot | null>(null)
watch(plot, (p) => {
  if (p) shown.value = p
})

const geo = computed(() => {
  const p = shown.value
  const m = margin.value
  const w = width.value
  const h = height.value
  const pw = Math.max(1, w - m.l - m.r)
  const ph = Math.max(1, h - m.t - m.b)
  const cx = m.l + pw / 2
  const cy = m.t + ph / 2
  if (!p) return { pw, ph, cx, cy, points: [], xt: [], yt: [], fit: '', p: null }
  const sx = (v: number) => m.l + ((v - p.xs.min) / (p.xs.max - p.xs.min)) * pw
  const sy = (v: number) => m.t + ph - ((v - p.ys.min) / (p.ys.max - p.ys.min)) * ph
  const xd = stepDecimals(p.xs.step)
  const yd = stepDecimals(p.ys.step)
  const fit = p.fit
    ? `M${sx(p.xs.min)} ${sy(p.fit.slope * p.xs.min + p.fit.intercept)}L${sx(p.xs.max)} ${sy(p.fit.slope * p.xs.max + p.fit.intercept)}`
    : ''
  return {
    pw,
    ph,
    cx,
    cy,
    p,
    fit,
    points: p.points.map((pt) => ({ ...pt, px: sx(pt.x), py: sy(pt.y) })),
    xt: p.xs.ticks.map((t) => ({ v: t, pos: sx(t), text: formatNumber(t, xd) })),
    yt: p.ys.ticks.map((t) => ({ v: t, pos: sy(t), text: formatNumber(t, yd) })),
  }
})

const active = ref<string | null>(null)
const activePoint = computed(() => geo.value.points.find((p) => p.code === active.value) ?? null)

const labels = computed(() => {
  const pts = geo.value.points
  if (!pts.length) return []
  const pick = new Set<string>()
  const by = (f: (p: (typeof pts)[number]) => number) => {
    let lo = pts[0]!
    let hi = pts[0]!
    for (const p of pts) {
      if (f(p) < f(lo)) lo = p
      if (f(p) > f(hi)) hi = p
    }
    pick.add(hi.code)
    pick.add(lo.code)
  }
  by((p) => p.x)
  by((p) => p.y)
  if (highlight.value) pick.add(highlight.value)
  const placed: { x1: number; x2: number; y1: number; y2: number }[] = []
  const out: { code: string; text: string; x: number; y: number; end: boolean }[] = []
  const ordered = [...pts].sort(
    (a, b) => Number(b.code === highlight.value) - Number(a.code === highlight.value),
  )
  for (const p of ordered) {
    if (!pick.has(p.code) || p.code === active.value) continue
    const tw = p.short.length * 13
    const end = p.px + 8 + tw > width.value - 4
    const x = end ? p.px - 9 : p.px + 9
    const b = { x1: end ? x - tw : x, x2: end ? x : x + tw, y1: p.py - 10, y2: p.py + 8 }
    if (placed.some((o) => b.x1 < o.x2 && b.x2 > o.x1 && b.y1 < o.y2 && b.y2 > o.y1)) continue
    placed.push(b)
    out.push({ code: p.code, text: p.short, x, y: p.py + 4, end })
  }
  return out
})

const tipStyle = computed(() => {
  const p = activePoint.value
  if (!p) return {}
  const left = Math.min(Math.max(p.px, 84), width.value - 84)
  const below = p.py < 90
  return {
    left: `${left}px`,
    top: `${p.py}px`,
    transform: below ? 'translate(-50%, 0.9rem)' : 'translate(-50%, calc(-100% - 0.9rem))',
  }
})

function pointLabel(p: { name: string; x: number; y: number }) {
  return `${p.name}，${xName.value} ${withUnit(p.x, props.x)}，${yName.value} ${withUnit(p.y, props.y)}`
}

// 第一次出現時點從中心散開，回歸線由左往右畫
const reducedMotion =
  typeof window !== 'undefined' && !!window.matchMedia?.('(prefers-reduced-motion: reduce)').matches
const spread = ref(reducedMotion)
watch(shown, async (p) => {
  if (!p || spread.value) return
  await nextTick()
  if (typeof requestAnimationFrame === 'undefined') {
    spread.value = true
    return
  }
  requestAnimationFrame(() => requestAnimationFrame(() => (spread.value = true)))
})

onMounted(async () => {
  try {
    info.value = new Map((await getComponents()).map((c) => [c.slug, c]))
  } catch {
    // 單位讀不到時不顯示單位
  }
})

onMounted(() => {
  watch(
    () => [props.x, props.y] as const,
    ([x, y]) => {
      load(x)
      load(y)
    },
    { immediate: true },
  )
  const el = box.value
  if (!el) return
  if (el.clientWidth > 0) width.value = el.clientWidth
  if (typeof ResizeObserver === 'undefined') return
  observer = new ResizeObserver((entries) => {
    const w = Math.round(entries[0]?.contentRect.width ?? 0)
    if (w > 0) width.value = w
  })
  observer.observe(el)
})

onBeforeUnmount(() => observer?.disconnect())

function rText(v: number | null | undefined) {
  return v === null || v === undefined ? '—' : formatNumber(v, 2)
}
</script>

<template>
  <div class="page">
    <div class="page-title">
      <h1>
        <span class="mi" aria-hidden="true">insights</span>
        交叉分析
      </h1>
      <span class="tools">
        <label class="pick">
          <span>橫軸</span>
          <select
            class="select"
            :value="x"
            @change="go(($event.target as HTMLSelectElement).value, y)"
          >
            <optgroup v-for="g in groups" :key="g.group" :label="g.group">
              <option v-for="i in g.items" :key="i.slug" :value="i.slug">{{ i.name }}</option>
            </optgroup>
          </select>
        </label>
        <button type="button" class="swap" title="交換橫軸和縱軸" @click="swap">
          <span class="mi" aria-hidden="true">swap_horiz</span>
          <span class="visually-hidden">交換橫軸和縱軸</span>
        </button>
        <label class="pick">
          <span>縱軸</span>
          <select
            class="select"
            :value="y"
            @change="go(x, ($event.target as HTMLSelectElement).value)"
          >
            <optgroup v-for="g in groups" :key="g.group" :label="g.group">
              <option v-for="i in g.items" :key="i.slug" :value="i.slug">{{ i.name }}</option>
            </optgroup>
          </select>
        </label>
      </span>
    </div>

    <p v-if="unknown" class="notice">查無此指標</p>
    <template v-else>
      <div class="layout">
        <section class="chart card" aria-labelledby="analysis-chart-title">
          <h2 id="analysis-chart-title">{{ xName }}與{{ yName }}</h2>
          <p class="hint">每個點是一個縣市。斜線是整體的趨勢。</p>
          <div ref="box" class="box" :style="{ height: `${height}px` }">
            <svg
              :viewBox="`0 0 ${width} ${height}`"
              role="group"
              :aria-label="`${xName}與${yName}的散佈圖`"
              @mouseleave="active = null"
            >
              <defs>
                <clipPath id="analysis-plot-clip">
                  <rect :x="margin.l" :y="margin.t" :width="geo.pw" :height="geo.ph" />
                </clipPath>
              </defs>
              <g aria-hidden="true">
                <line
                  v-for="t in geo.yt"
                  :key="`y${t.v}`"
                  class="grid"
                  :x1="margin.l"
                  :x2="margin.l + geo.pw"
                  :y1="t.pos"
                  :y2="t.pos"
                />
                <text
                  v-for="t in geo.yt"
                  :key="`yt${t.v}`"
                  class="tick"
                  :x="margin.l - 6"
                  :y="t.pos + 4"
                  text-anchor="end"
                >
                  {{ t.text }}
                </text>
                <line
                  v-for="t in geo.xt"
                  :key="`x${t.v}`"
                  class="grid"
                  :x1="t.pos"
                  :x2="t.pos"
                  :y1="margin.t"
                  :y2="margin.t + geo.ph"
                />
                <text
                  v-for="t in geo.xt"
                  :key="`xt${t.v}`"
                  class="tick"
                  :x="t.pos"
                  :y="margin.t + geo.ph + 18"
                  text-anchor="middle"
                >
                  {{ t.text }}
                </text>
                <line
                  class="axis"
                  :x1="margin.l"
                  :x2="margin.l + geo.pw"
                  :y1="margin.t + geo.ph"
                  :y2="margin.t + geo.ph"
                />
                <line
                  class="axis"
                  :x1="margin.l"
                  :x2="margin.l"
                  :y1="margin.t"
                  :y2="margin.t + geo.ph"
                />
                <text
                  class="axis-title"
                  :x="margin.l + geo.pw / 2"
                  :y="height - 6"
                  text-anchor="middle"
                >
                  {{ xName }}
                  <tspan v-if="unit(x)" class="unit" dx="6">{{ unit(x) }}</tspan>
                </text>
                <text class="axis-title" x="0" y="14">
                  {{ yName }}
                  <tspan v-if="unit(y)" class="unit" dx="6">{{ unit(y) }}</tspan>
                </text>
                <path
                  class="fit"
                  :class="{ draw: spread, wait: !spread }"
                  :d="geo.fit || 'M0 0'"
                  :visibility="geo.fit ? 'visible' : 'hidden'"
                  pathLength="1"
                  clip-path="url(#analysis-plot-clip)"
                />
              </g>
              <g role="list" aria-label="各縣市">
                <g
                  v-for="(p, i) in geo.points"
                  :key="p.code"
                  class="pt"
                  :class="{ on: active === p.code, mine: highlight === p.code }"
                  role="listitem"
                  tabindex="0"
                  :aria-label="pointLabel(p)"
                  :style="{
                    transform: `translate(${spread ? p.px : geo.cx}px, ${spread ? p.py : geo.cy}px)`,
                    transitionDelay: `${i * 18}ms`,
                  }"
                  @focus="active = p.code"
                  @blur="active = null"
                  @mouseenter="active = p.code"
                >
                  <circle class="hit" r="14" />
                  <circle class="dot" r="6" />
                </g>
              </g>
              <g aria-hidden="true">
                <text
                  v-for="l in labels"
                  :key="`l${l.code}`"
                  class="label"
                  :class="{ show: spread }"
                  :x="l.x"
                  :y="l.y"
                  :text-anchor="l.end ? 'end' : 'start'"
                >
                  {{ l.text }}
                </text>
              </g>
            </svg>
            <div v-if="activePoint" class="tip" :style="tipStyle" aria-hidden="true">
              <span class="tip-name">{{ activePoint.name }}</span>
              <span>{{ xName }} {{ withUnit(activePoint.x, x) }}</span>
              <span>{{ yName }} {{ withUnit(activePoint.y, y) }}</span>
            </div>
            <div v-if="!ready && !loadFailed" class="skeleton cover"></div>
            <p v-if="loadFailed" class="cover failed">資料暫時讀不到，請稍後再試。</p>
          </div>
        </section>

        <section class="result card" aria-labelledby="analysis-result-title">
          <h2 id="analysis-result-title">相關程度</h2>
          <p class="r">
            <span class="r-name">相關係數 r</span>
            <span class="r-value" :class="{ placeholder: !stats }">{{
              stats ? rText(stats.r) : ''
            }}</span>
          </p>
          <p class="verdict" :class="{ placeholder: !verdict }">{{ verdict?.label }}</p>
          <p class="sentence">{{ verdict?.sentence }}</p>
          <dl class="facts">
            <div>
              <dt>Spearman 等級相關</dt>
              <dd>{{ stats ? rText(stats.rho) : '—' }}</dd>
            </div>
            <div>
              <dt>縣市數</dt>
              <dd>{{ stats ? `${stats.n} 個` : '—' }}</dd>
            </div>
          </dl>
          <p v-if="skewed" class="caveat">
            r 和 Spearman 差很多，可能是少數縣市特別高或特別低。看圖上離其他點很遠的縣市。
          </p>
          <p class="caveat">相關不代表因果，可能有其他原因同時影響兩者。</p>
        </section>
      </div>

      <section class="pairs-section" aria-labelledby="analysis-pairs-title">
        <h2 id="analysis-pairs-title">推薦組合</h2>
        <ul class="pairs">
          <li v-for="p in ANALYSIS_PAIRS" :key="`${p.x}/${p.y}`">
            <RouterLink
              class="pair card"
              :to="`/analysis/${p.x}/${p.y}`"
              replace
              :aria-current="p.x === x && p.y === y ? 'true' : undefined"
            >
              <span class="pair-title">{{ p.title }}</span>
              <span class="pair-sub"
                >{{ findIndicator(p.x)?.name }} 與 {{ findIndicator(p.y)?.name }}</span
              >
            </RouterLink>
          </li>
        </ul>
      </section>

      <details class="data card">
        <summary>看完整資料</summary>
        <table>
          <caption class="visually-hidden">
            各縣市的{{
              xName
            }}與{{
              yName
            }}
          </caption>
          <thead>
            <tr>
              <th scope="col">縣市</th>
              <th scope="col" class="num">
                {{ xName }}<span v-if="unit(x)" class="unit">{{ unit(x) }}</span>
              </th>
              <th scope="col" class="num">
                {{ yName }}<span v-if="unit(y)" class="unit">{{ unit(y) }}</span>
              </th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="r in rows" :key="r.code">
              <th scope="row">{{ r.name }}</th>
              <td class="num">{{ formatNumber(r.x, decimals(x)) }}</td>
              <td class="num">{{ formatNumber(r.y, decimals(y)) }}</td>
            </tr>
          </tbody>
        </table>
      </details>
    </template>
  </div>
</template>

<style scoped>
.page-title {
  flex-wrap: wrap;
  row-gap: 0.4rem;
  padding-bottom: 0.4rem;
}
.page-title > h1 {
  white-space: nowrap;
}
.page-title .tools {
  flex-wrap: wrap;
  min-width: 0;
  max-width: 100%;
}
.pick {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  min-width: 0;
  max-width: 100%;
}
.pick span {
  color: var(--text-secondary);
  font-size: var(--font-ms);
  white-space: nowrap;
}
.pick .select {
  min-width: 0;
  max-width: 100%;
}
.swap {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 2.25rem;
  height: 2.25rem;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--surface);
  color: var(--text-primary);
  cursor: pointer;
}
.notice {
  color: var(--text-muted);
  max-width: 40em;
}
.layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: var(--font-m);
  margin-bottom: var(--font-m);
}
@media (min-width: 80em) {
  .layout {
    grid-template-columns: minmax(0, 1fr) 20em;
    align-items: start;
  }
}
h2 {
  margin: 0 0 0.4rem;
  font-size: var(--font-m);
  font-weight: 700;
}
.chart,
.result {
  padding: var(--font-ms) var(--font-m);
  min-width: 0;
}
.hint {
  max-width: 40em;
  margin-bottom: 0.6rem;
  color: var(--text-muted);
  font-size: var(--font-ms);
}
.box {
  position: relative;
  width: 100%;
  overflow: hidden;
}
svg {
  display: block;
  width: 100%;
  height: 100%;
  overflow: visible;
}
.grid {
  stroke: var(--border);
  stroke-width: 1;
}
.axis {
  stroke: var(--border-strong);
  stroke-width: 1;
}
.tick {
  fill: var(--text-muted);
  font-size: var(--font-s);
  font-variant-numeric: tabular-nums;
}
.axis-title {
  fill: var(--text-secondary);
  font-size: 0.8125rem;
}
.unit {
  fill: var(--text-muted);
  color: var(--text-muted);
  font-size: var(--font-s);
}
.fit {
  fill: none;
  stroke: var(--warning-text);
  stroke-width: 2;
  stroke-linecap: round;
  transition: d 0.7s ease;
}
.fit.wait {
  opacity: 0;
}
.fit.draw {
  animation: fit-draw 0.9s 0.55s ease-out both;
}
@keyframes fit-draw {
  from {
    stroke-dasharray: 1 1;
    stroke-dashoffset: 1;
  }
  to {
    stroke-dasharray: 1 1;
    stroke-dashoffset: 0;
  }
}
.pt {
  cursor: default;
  outline: none;
  transition: transform 0.7s cubic-bezier(0.2, 0.8, 0.2, 1);
}
.hit {
  fill: transparent;
}
.dot {
  fill: var(--accent);
  stroke: var(--surface);
  stroke-width: 1.5;
  transition: r 0.15s;
}
.pt.on .dot {
  r: 8;
  stroke: var(--text-primary);
  stroke-width: 2;
}
.pt:focus-visible .dot {
  stroke: var(--focus);
  stroke-width: 3;
}
.pt.mine .dot {
  r: 8;
  fill: #d97706;
  stroke: var(--surface);
  stroke-width: 2;
}
.label {
  fill: var(--text-primary);
  stroke: var(--surface);
  stroke-width: 3px;
  stroke-linejoin: round;
  paint-order: stroke;
  font-size: var(--font-s);
  opacity: 0;
  transition: opacity 0.3s 0.6s;
  pointer-events: none;
}
.label.show {
  opacity: 1;
}
.tip {
  position: absolute;
  z-index: 1;
  display: flex;
  flex-direction: column;
  gap: 0.1rem;
  min-width: 9rem;
  max-width: 14rem;
  padding: 0.4rem 0.6rem;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--surface);
  box-shadow: 0 0.2rem 0.6rem rgb(0 0 0 / 15%);
  color: var(--text-primary);
  font-size: var(--font-s);
  line-height: 1.4;
  pointer-events: none;
}
.tip-name {
  font-size: 0.875rem;
  font-weight: 700;
}
.cover {
  position: absolute;
  inset: 0;
  margin: 0;
}
.failed {
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--text-muted);
}
.result {
  max-width: 40em;
}
.r {
  display: flex;
  flex-direction: column;
  margin-top: 0.4rem;
}
.r-name {
  color: var(--text-muted);
  font-size: var(--font-ms);
}
.r-value {
  min-height: 1.2em;
  font-size: 2.75rem;
  font-weight: 700;
  line-height: 1.2;
  font-variant-numeric: tabular-nums;
}
.verdict {
  min-height: 1.5em;
  margin-top: 0.3rem;
  color: var(--accent);
  font-size: var(--font-l);
  font-weight: 700;
}
.sentence {
  min-height: 3em;
  margin-top: 0.2rem;
  color: var(--text-primary);
  font-size: var(--font-ms);
}
.placeholder {
  display: block;
  border-radius: var(--radius);
  background: var(--surface-muted);
}
.r-value.placeholder {
  width: 6rem;
  height: 1.2em;
}
.verdict.placeholder {
  width: 8rem;
  height: 1.5em;
  min-height: 0;
}
.facts {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0.6rem;
  margin: 0.8rem 0 0;
  padding: 0.6rem 0 0;
  border-top: 1px solid var(--border);
}
.facts dt {
  color: var(--text-muted);
  font-size: var(--font-s);
}
.facts dd {
  margin: 0;
  font-size: var(--font-ms);
  font-variant-numeric: tabular-nums;
}
.caveat {
  margin-top: 0.8rem;
  padding: 0.5rem 0.7rem;
  border-radius: var(--radius);
  background: var(--surface-muted);
  color: var(--text-secondary);
  font-size: var(--font-ms);
}
.pairs-section {
  margin-bottom: var(--font-m);
}
.pairs {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 0.6rem;
  margin: 0;
  padding: 0;
  list-style: none;
}
@media (min-width: 40em) {
  .pairs {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
@media (min-width: 75em) {
  .pairs {
    grid-template-columns: repeat(4, minmax(0, 1fr));
  }
}
.pair {
  display: flex;
  flex-direction: column;
  gap: 0.2rem;
  height: 100%;
  padding: 0.7rem 0.9rem;
  border: 1px solid transparent;
  color: var(--text-primary);
  text-decoration: none;
}
.pair:hover {
  border-color: var(--border-strong);
}
.pair[aria-current='true'] {
  border-color: var(--accent);
  background: var(--accent-soft);
}
.pair-title {
  font-size: var(--font-ms);
}
.pair-sub {
  color: var(--text-muted);
  font-size: var(--font-s);
}
.data {
  padding: var(--font-ms) var(--font-m);
}
.data summary {
  cursor: pointer;
  font-size: var(--font-ms);
}
.data table {
  width: 100%;
  max-width: 40em;
  margin-top: 0.6rem;
  border-collapse: collapse;
  font-size: var(--font-ms);
}
.data th,
.data td {
  padding: 0.35rem 0.5rem 0.35rem 0;
  border-bottom: 1px solid var(--border);
  text-align: left;
  font-weight: 400;
}
.data thead th {
  font-weight: 700;
}
.data .num {
  text-align: right;
  font-variant-numeric: tabular-nums;
}
.data .unit {
  display: block;
  font-weight: 400;
}
@media (prefers-reduced-motion: reduce) {
  .pt,
  .dot,
  .label,
  .fit {
    transition: none;
  }
  .fit.draw {
    animation: none;
  }
}
</style>
