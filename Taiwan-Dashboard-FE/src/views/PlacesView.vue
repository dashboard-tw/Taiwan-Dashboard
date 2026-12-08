<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import * as maplibregl from 'maplibre-gl'
import type { GeoJSONSource, Map as MapLibreMap, MapLayerMouseEvent } from 'maplibre-gl'
import { computed, nextTick, onBeforeUnmount, onMounted, ref, shallowRef, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  distanceText,
  getNearbyPlaces,
  getPlaceCategories,
  getPlaceDetail,
  getPlacePoints,
  type NearPlace,
  type PlaceCategory,
  type PlaceDetail,
} from '../api/places'
import { usePageTitle } from '../composables/usePageTitle'
import { applyBasemapTheme, basemapStyle, MAP_LIMITS, TAIWAN } from '../lib/basemap'
import { formatNumber } from '../lib/format'
import {
  clusterImage,
  IMAGE_RATIO,
  PlaceCluster,
  pointImage,
  type PointProps,
} from '../lib/placeCluster'
import { DEFAULT_PLACES, PLACE_GROUPS, placeStyle } from '../lib/placeStyle'
import { resolvedTheme } from '../theme'

usePageTitle('生活地圖')

const route = useRoute()
const router = useRouter()

const NEAR_ZOOM = 12
const OSM_ATTRIBUTION =
  '<a href="https://www.openstreetmap.org/copyright" target="_blank" rel="noopener">© OpenStreetMap 貢獻者</a>'

const categories = ref<PlaceCategory[]>([])
const enabled = ref<string[]>([])
const message = ref('')
const el = ref<HTMLDivElement | null>(null)
const map = shallowRef<MapLibreMap | null>(null)
const ready = ref(false)
const zoom = ref(7)
const center = ref<{ lat: number; lon: number } | null>(null)
const mine = ref<{ lat: number; lon: number } | null>(null)
const locating = ref(false)
const q = ref('')
const near = ref<NearPlace[]>([])
const nearLoading = ref(false)
const nearFailed = ref(false)
const selected = ref<PlaceDetail | null>(null)
const detailEl = ref<HTMLElement | null>(null)

const reduceMotion =
  typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches

const byID = computed(() => new Map(categories.value.map((c) => [c.id, c])))
const groups = computed(() =>
  PLACE_GROUPS.map((g) => ({
    name: g,
    list: categories.value.filter((c) => c.group === g && c.count > 0),
  })).filter((g) => g.list.length),
)
const origin = computed(() => mine.value ?? center.value)
const searching = computed(() => q.value.trim() !== '')
const canList = computed(
  () => enabled.value.length > 0 && (!!mine.value || searching.value || zoom.value >= NEAR_ZOOM),
)
const OSM = 'OpenStreetMap 貢獻者'
const sources = computed(() => {
  const names = new Set(enabled.value.map((id) => byID.value.get(id)?.source).filter(Boolean))
  names.delete(OSM)
  const osm = enabled.value
    .filter((id) => byID.value.get(id)?.source === OSM)
    .map((id) => byID.value.get(id)!.name)
  return { gov: [...names].join('、'), osm: osm.join('、') }
})

function readQuery(): string[] {
  const raw = typeof route.query.c === 'string' ? route.query.c : ''
  const list = raw
    .split(',')
    .filter((id) => byID.value.has(id))
    .filter((id, i, a) => a.indexOf(id) === i)
  return raw ? list : DEFAULT_PLACES.filter((id) => byID.value.has(id))
}

function writeQuery() {
  const c = enabled.value.join(',')
  const same = c === DEFAULT_PLACES.join(',')
  if ((route.query.c ?? '') === (same ? '' : c)) return
  void router.replace({ query: same ? {} : { c: c || 'none' } })
}

function toggle(id: string, on: boolean) {
  const set = new Set(enabled.value)
  if (on) set.add(id)
  else set.delete(id)
  enabled.value = categories.value.map((c) => c.id).filter((x) => set.has(x))
  writeQuery()
}

const QUICK = [
  { label: '7-ELEVEN', q: '7-eleven', c: 'convenience' },
  { label: '全家', q: '全家', c: 'convenience' },
  { label: '萊爾富', q: '萊爾富', c: 'convenience' },
  { label: 'OK 超商', q: 'ok超商', c: 'convenience' },
  { label: '全聯', q: '全聯', c: 'supermarket' },
  { label: '家樂福', q: '家樂福', c: 'supermarket' },
  { label: '星巴克', q: '星巴克', c: 'cafe' },
  { label: '路易莎', q: '路易莎', c: 'cafe' },
]

function quickSearch(item: (typeof QUICK)[number]) {
  if (!enabled.value.includes(item.c)) toggle(item.c, true)
  q.value = item.q
}

type PointFeature = GeoJSON.Feature<GeoJSON.Point, PointProps>
const points = new Map<string, PointFeature[]>()
const clusters = new Map<string, PlaceCluster>()
const shown = new Set<string>()

let iconFont: Promise<unknown> | null = null
function loadIconFont() {
  iconFont ??= document.fonts
    ? Promise.all([
        document.fonts.load('17px "Material Icons Round"', 'wc'),
        document.fonts.load('700 12px "Noto Sans TC"', '0123456789k'),
      ]).catch(() => undefined)
    : Promise.resolve()
  return iconFont
}

const loading = ref<string[]>([])
function setLoading(id: string, on: boolean) {
  loading.value = on ? [...loading.value, id] : loading.value.filter((x) => x !== id)
  updateViewCounts()
}

async function show(id: string) {
  const m = map.value
  if (!m || shown.has(id)) return
  shown.add(id)
  let data = points.get(id)
  if (!data) {
    setLoading(id, true)
    try {
      const [p] = await Promise.all([
        getPlacePoints(id, byID.value.get(id)?.count ?? 0),
        loadIconFont(),
      ])
      data = p.ids.map((pid, i) => ({
        type: 'Feature',
        geometry: { type: 'Point', coordinates: [p.coords[2 * i]!, p.coords[2 * i + 1]!] },
        properties: { id: pid, c: id },
      }))
      points.set(id, data)
    } catch {
      shown.delete(id)
      message.value = '地點資料載入失敗，請稍後再試'
      return
    } finally {
      setLoading(id, false)
    }
  }
  if (!shown.has(id) || m.getSource(`p-${id}`)) return
  m.addSource(`p-${id}`, { type: 'geojson', data: { type: 'FeatureCollection', features: [] } })
  const before = m.getLayer('hits') ? 'hits' : undefined
  const dim = searching.value ? 0.25 : 1
  m.addLayer(
    {
      id: `pc-${id}`,
      type: 'symbol',
      source: `p-${id}`,
      filter: ['has', 'point_count'],
      layout: {
        'icon-image': ['concat', `pcl-${id}-`, ['get', 'point_count_abbreviated']],
        'icon-size': reduceMotion ? 1 : 0,
        'icon-allow-overlap': true,
        'icon-ignore-placement': true,
      },
      paint: { 'icon-opacity': dim },
    },
    before,
  )
  m.addLayer(
    {
      id: `pp-${id}`,
      type: 'symbol',
      source: `p-${id}`,
      filter: ['!', ['has', 'point_count']],
      layout: {
        'icon-image': `ppt-${id}`,
        'icon-size': pointSize(reduceMotion ? 1 : 0),
        'icon-allow-overlap': true,
        'icon-ignore-placement': true,
      },
      paint: { 'icon-opacity': dim },
    },
    before,
  )
  const pc = new PlaceCluster(m, `p-${id}`, data, !reduceMotion)
  clusters.set(id, pc)
  pc.update()
  updateViewCounts()
  if (!reduceMotion) grow(id)
}

function pointSize(k: number): maplibregl.ExpressionSpecification {
  return [
    'interpolate',
    ['linear'],
    ['zoom'],
    7,
    0.45 * k,
    12,
    0.68 * k,
    15,
    0.95 * k,
    17,
    1.15 * k,
  ]
}

// 點位從 0 長出來，稍微超過再回到原本大小
function grow(id: string) {
  const start = performance.now()
  const step = (now: number) => {
    const m = map.value
    if (!m || !m.getLayer(`pp-${id}`)) return
    const t = Math.min(1, (now - start) / 480)
    const c = 1.7
    const k = Math.max(0, 1 + (c + 1) * Math.pow(t - 1, 3) + c * Math.pow(t - 1, 2))
    m.setLayoutProperty(`pc-${id}`, 'icon-size', k)
    m.setLayoutProperty(`pp-${id}`, 'icon-size', pointSize(k))
    if (t < 1) requestAnimationFrame(step)
  }
  requestAnimationFrame(step)
}

function addPlaceImage(name: string) {
  const m = map.value
  if (!m || m.hasImage(name)) return
  const cl = /^pcl-([a-z]+)-(.+)$/.exec(name)
  if (cl) {
    m.addImage(name, clusterImage(placeStyle(cl[1]!).color, cl[2]!), { pixelRatio: IMAGE_RATIO })
    return
  }
  const pt = /^ppt-([a-z]+)$/.exec(name)
  if (pt) {
    const st = placeStyle(pt[1]!)
    m.addImage(name, pointImage(st.color, st.icon), { pixelRatio: IMAGE_RATIO })
  }
}

const viewCounts = ref<{ id: string; count: number | null }[]>([])
const viewMax = computed(() => Math.max(1, ...viewCounts.value.map((v) => v.count ?? 0)))
function updateViewCounts() {
  viewCounts.value = enabled.value
    .filter((id) => clusters.has(id) || loading.value.includes(id))
    .map((id) => ({ id, count: clusters.get(id)?.countInView() ?? null }))
}

let lastZoom = -1
function refreshClusters() {
  const m = map.value
  if (!m) return
  const z = Math.floor(m.getZoom())
  if (z === lastZoom) return
  lastZoom = z
  for (const pc of clusters.values()) pc.update()
}

function hide(id: string) {
  const m = map.value
  shown.delete(id)
  clusters.get(id)?.stop()
  clusters.delete(id)
  if (!m) return
  for (const l of [`pc-${id}`, `pp-${id}`]) if (m.getLayer(l)) m.removeLayer(l)
  if (m.getSource(`p-${id}`)) m.removeSource(`p-${id}`)
  updateViewCounts()
}

function syncLayers() {
  if (!ready.value) return
  for (const id of [...shown]) if (!enabled.value.includes(id)) hide(id)
  for (const id of enabled.value) void show(id)
  bindLayerEvents()
}

const bound = new Set<string>()
function bindLayerEvents() {
  const m = map.value
  if (!m) return
  for (const id of enabled.value) {
    if (bound.has(id)) continue
    bound.add(id)
    m.on('click', `pp-${id}`, (e: MapLayerMouseEvent) => {
      const f = e.features?.[0]
      if (f) void select(id, String(f.properties?.id))
    })
    m.on('click', `pc-${id}`, (e: MapLayerMouseEvent) => {
      const f = e.features?.[0]
      const pc = clusters.get(id)
      if (!f || !pc) return
      const z = pc.expansionZoom(Number(f.properties?.cluster_id))
      m.easeTo({
        center: (f.geometry as GeoJSON.Point).coordinates as [number, number],
        zoom: z,
        duration: reduceMotion ? 0 : 700,
      })
    })
    for (const l of [`pp-${id}`, `pc-${id}`]) {
      m.on('mouseenter', l, () => (m.getCanvas().style.cursor = 'pointer'))
      m.on('mouseleave', l, () => (m.getCanvas().style.cursor = ''))
    }
  }
}

let detailToken = 0
async function select(category: string, id: string, fly = false) {
  const token = ++detailToken
  try {
    const d = await getPlaceDetail(category, id)
    if (token !== detailToken) return
    selected.value = d
    markSelected(d)
    if (fly) {
      map.value?.flyTo({
        center: [d.lon, d.lat],
        zoom: Math.max(map.value.getZoom(), 16),
        duration: reduceMotion ? 0 : 900,
      })
    }
    await nextTick()
    detailEl.value?.focus()
  } catch {
    if (token === detailToken) message.value = '這個地點的資料載入失敗'
  }
}

function markSelected(d: PlaceDetail | null) {
  const src = map.value?.getSource('sel') as GeoJSONSource | undefined
  src?.setData({
    type: 'FeatureCollection',
    features: d
      ? [
          {
            type: 'Feature',
            geometry: { type: 'Point', coordinates: [d.lon, d.lat] },
            properties: { color: placeStyle(d.category).color },
          },
        ]
      : [],
  })
}

function closeDetail() {
  selected.value = null
  detailToken++
  markSelected(null)
}

function onKey(e: KeyboardEvent) {
  if (e.key === 'Escape' && selected.value) closeDetail()
}

function locate() {
  if (!('geolocation' in navigator)) {
    message.value = '這個瀏覽器不支援定位'
    return
  }
  locating.value = true
  message.value = ''
  navigator.geolocation.getCurrentPosition(
    (pos) => {
      locating.value = false
      const p = { lat: pos.coords.latitude, lon: pos.coords.longitude }
      if (p.lat < 21.5 || p.lat > 26.5 || p.lon < 118 || p.lon > 122.5) {
        message.value = '你的位置不在臺灣'
        return
      }
      mine.value = p
      const src = map.value?.getSource('me') as GeoJSONSource | undefined
      src?.setData({
        type: 'FeatureCollection',
        features: [
          {
            type: 'Feature',
            geometry: { type: 'Point', coordinates: [p.lon, p.lat] },
            properties: {},
          },
        ],
      })
      map.value?.flyTo({ center: [p.lon, p.lat], zoom: 15, duration: reduceMotion ? 0 : 900 })
    },
    () => {
      locating.value = false
      message.value = '無法取得你的位置，可以直接移動地圖'
    },
    { enableHighAccuracy: true, timeout: 10000, maximumAge: 60000 },
  )
}

function clearMine() {
  mine.value = null
  const src = map.value?.getSource('me') as GeoJSONSource | undefined
  src?.setData({ type: 'FeatureCollection', features: [] })
}

let nearTimer: ReturnType<typeof setTimeout> | undefined
let nearAbort: AbortController | null = null
function scheduleNear() {
  clearTimeout(nearTimer)
  nearTimer = setTimeout(loadNear, 350)
}
async function loadNear() {
  nearAbort?.abort()
  const o = origin.value
  if (!canList.value || !o) {
    near.value = []
    nearLoading.value = false
    return
  }
  const ctl = new AbortController()
  nearAbort = ctl
  nearLoading.value = true
  nearFailed.value = false
  try {
    near.value = await getNearbyPlaces(o.lat, o.lon, enabled.value, q.value.trim(), ctl.signal)
  } catch (e) {
    if ((e as Error).name === 'AbortError') return
    near.value = []
    nearFailed.value = true
  }
  if (nearAbort === ctl) nearLoading.value = false
}

watch([enabled, q, mine], scheduleNear, { deep: true })

// 搜尋時其他點變淡，只突顯搜尋結果
watch([near, searching], () => {
  const m = map.value
  if (!m || !ready.value) return
  for (const id of shown) {
    if (!m.getLayer(`pp-${id}`)) continue
    for (const l of [`pc-${id}`, `pp-${id}`])
      m.setPaintProperty(l, 'icon-opacity', searching.value ? 0.25 : 1)
  }
  const src = m.getSource('hits') as GeoJSONSource | undefined
  src?.setData({
    type: 'FeatureCollection',
    features: searching.value
      ? near.value.map((p) => ({
          type: 'Feature',
          geometry: { type: 'Point', coordinates: [p.lon, p.lat] },
          properties: { id: p.id, c: p.category, color: placeStyle(p.category).color },
        }))
      : [],
  })
})
watch(enabled, syncLayers)

function readView() {
  const m = map.value
  if (!m) return
  zoom.value = m.getZoom()
  const c = m.getCenter()
  center.value = { lat: c.lat, lon: c.lng }
  if (!mine.value || searching.value) scheduleNear()
}

watch(resolvedTheme, () => {
  if (map.value && ready.value) applyBasemapTheme(map.value)
})

onMounted(async () => {
  window.addEventListener('keydown', onKey)
  const m = new maplibregl.Map({
    container: el.value!,
    style: basemapStyle(),
    bounds: TAIWAN,
    ...MAP_LIMITS,
    fitBoundsOptions: { padding: 20 },
    maxZoom: 18,
    dragRotate: false,
    attributionControl: { compact: true, customAttribution: OSM_ATTRIBUTION },
  })
  m.touchZoomRotate.disableRotation()
  m.addControl(new maplibregl.NavigationControl({ showCompass: false }), 'top-right')
  map.value = m
  if (import.meta.env.DEV) (window as unknown as { __map: MapLibreMap }).__map = m
  m.on('load', () => {
    m.addSource('hits', { type: 'geojson', data: { type: 'FeatureCollection', features: [] } })
    m.addLayer({
      id: 'hits',
      type: 'symbol',
      source: 'hits',
      layout: {
        'icon-image': ['concat', 'ppt-', ['get', 'c']],
        'icon-size': 1,
        'icon-allow-overlap': true,
        'icon-ignore-placement': true,
      },
    })
    m.on('click', 'hits', (e: MapLayerMouseEvent) => {
      const f = e.features?.[0]
      if (f) void select(String(f.properties?.c), String(f.properties?.id))
    })
    m.on('mouseenter', 'hits', () => (m.getCanvas().style.cursor = 'pointer'))
    m.on('mouseleave', 'hits', () => (m.getCanvas().style.cursor = ''))
    m.addSource('sel', { type: 'geojson', data: { type: 'FeatureCollection', features: [] } })
    m.addLayer({
      id: 'sel',
      type: 'circle',
      source: 'sel',
      paint: {
        'circle-radius': 13,
        'circle-color': 'rgba(0,0,0,0)',
        'circle-stroke-color': ['get', 'color'],
        'circle-stroke-width': 3,
      },
    })
    m.addSource('me', { type: 'geojson', data: { type: 'FeatureCollection', features: [] } })
    m.addLayer({
      id: 'me',
      type: 'circle',
      source: 'me',
      paint: {
        'circle-radius': 7,
        'circle-color': '#2563eb',
        'circle-stroke-color': '#ffffff',
        'circle-stroke-width': 3,
      },
    })
    ready.value = true
    readView()
    syncLayers()
  })
  m.on('moveend', readView)
  m.on('styleimagemissing', (e: { id: string }) => addPlaceImage(e.id))
  m.on('zoom', refreshClusters)
  m.on('moveend', () => {
    for (const pc of clusters.values()) pc.update()
    updateViewCounts()
  })
  try {
    categories.value = await getPlaceCategories()
  } catch {
    message.value = '分類載入失敗，請稍後再試'
    return
  }
  enabled.value = readQuery()
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKey)
  clearTimeout(nearTimer)
  nearAbort?.abort()
  for (const pc of clusters.values()) pc.stop()
  map.value?.remove()
})

function googleMaps(d: PlaceDetail) {
  return `https://www.google.com/maps/search/?api=1&query=${d.lat},${d.lon}`
}
function directions(d: PlaceDetail) {
  return `https://www.google.com/maps/dir/?api=1&destination=${d.lat},${d.lon}`
}
const listTitle = computed(() => {
  if (searching.value)
    return mine.value ? '搜尋結果，離你最近的在前面' : '搜尋結果，離地圖中心最近的在前面'
  return mine.value ? '離你最近的地點' : '地圖中心附近的地點'
})
</script>

<template>
  <div class="page">
    <div class="page-title">
      <h1><span class="mi" aria-hidden="true">explore</span>生活地圖</h1>
      <span class="tools">
        <label class="search">
          <span class="visually-hidden">搜尋地點名稱</span>
          <span class="mi" aria-hidden="true">search</span>
          <input v-model="q" type="search" placeholder="搜尋店名或地點" maxlength="40" />
        </label>
        <button v-if="!mine" type="button" class="locate" :disabled="locating" @click="locate">
          <span class="mi" aria-hidden="true">my_location</span
          >{{ locating ? '定位中' : '用我的位置' }}
        </button>
        <button v-else type="button" class="locate" @click="clearMine">
          <span class="mi" aria-hidden="true">location_disabled</span>不用我的位置
        </button>
      </span>
    </div>

    <p v-if="message" class="notice" role="alert">{{ message }}</p>

    <div class="layout">
      <aside class="side" aria-label="地點分類與清單">
        <section class="card panel">
          <h2>分類</h2>
          <template v-if="categories.length">
            <fieldset v-for="g in groups" :key="g.name">
              <legend>{{ g.name }}</legend>
              <ul>
                <li v-for="c in g.list" :key="c.id">
                  <label class="cat">
                    <input
                      type="checkbox"
                      :checked="enabled.includes(c.id)"
                      @change="toggle(c.id, ($event.target as HTMLInputElement).checked)"
                    />
                    <span
                      class="mi dot"
                      :style="{ background: placeStyle(c.id).color }"
                      aria-hidden="true"
                      >{{ placeStyle(c.id).icon }}</span
                    >
                    <span class="cat-name">{{ c.name }}</span>
                    <span v-if="loading.includes(c.id)" class="cat-busy" aria-hidden="true" />
                    <span v-if="loading.includes(c.id)" class="visually-hidden">，載入中</span>
                    <span class="visually-hidden">，{{ formatNumber(c.count) }} 處</span>
                  </label>
                </li>
              </ul>
            </fieldset>
          </template>
          <div v-else class="ph cats" />
        </section>

        <section class="card panel near" :aria-busy="nearLoading">
          <h2>{{ listTitle }}</h2>
          <div v-if="!searching" class="quick" role="group" aria-label="常用店家">
            <button
              v-for="item in QUICK"
              :key="item.label"
              type="button"
              @click="quickSearch(item)"
            >
              {{ item.label }}
            </button>
          </div>
          <p v-if="!enabled.length" class="hint">請至少選一個分類。</p>
          <p v-else-if="!canList" class="hint">
            放大地圖或按「用我的位置」，這裡會列出最近的地點。
          </p>
          <p v-else-if="nearFailed" class="hint">清單載入失敗，請稍後再試。</p>
          <p v-else-if="!nearLoading && !near.length" class="hint">
            {{ searching ? '找不到符合的地點。' : '附近沒有這些地點。' }}
          </p>
          <ol v-if="canList && near.length" class="near-list" aria-live="off">
            <li v-for="p in near" :key="p.category + p.id">
              <button type="button" @click="select(p.category, p.id, true)">
                <span
                  class="mi dot small"
                  :style="{ background: placeStyle(p.category).color }"
                  aria-hidden="true"
                  >{{ placeStyle(p.category).icon }}</span
                >
                <span class="near-name">{{ p.name }}</span>
                <span class="near-meta"
                  >{{ byID.get(p.category)?.name }}・{{ distanceText(p.distance) }}</span
                >
              </button>
            </li>
          </ol>
        </section>
      </aside>

      <div class="map-area">
        <div ref="el" class="map" role="region" aria-label="生活地圖"></div>
        <div v-if="viewCounts.length" class="legend" role="group" aria-label="畫面中的地點數量">
          <p class="legend-title">畫面中</p>
          <ul aria-live="off">
            <li v-for="v in viewCounts" :key="v.id">
              <span class="lname">
                <span class="ldot" :style="{ background: placeStyle(v.id).color }" />
                {{ byID.get(v.id)?.name }}
              </span>
              <span class="lbar" :class="{ wait: v.count === null }" aria-hidden="true">
                <span
                  :style="{
                    width: v.count === null ? '' : `${(v.count / viewMax) * 100}%`,
                    background: placeStyle(v.id).color,
                  }"
                />
              </span>
              <span class="lnum">{{ v.count === null ? '載入中' : formatNumber(v.count) }}</span>
            </li>
          </ul>
        </div>
        <section
          v-if="selected"
          ref="detailEl"
          class="detail"
          tabindex="-1"
          aria-labelledby="place-name"
        >
          <header>
            <span
              class="mi dot"
              :style="{ background: placeStyle(selected.category).color }"
              aria-hidden="true"
              >{{ placeStyle(selected.category).icon }}</span
            >
            <div>
              <h2 id="place-name">{{ selected.name }}</h2>
              <p class="detail-cat">{{ byID.get(selected.category)?.name }}</p>
            </div>
            <button type="button" class="close" aria-label="關閉" @click="closeDetail">
              <span class="mi" aria-hidden="true">close</span>
            </button>
          </header>
          <p v-if="selected.address" class="address">{{ selected.address }}</p>
          <dl v-if="selected.rows.length">
            <template v-for="[k, v] in selected.rows" :key="k">
              <dt>{{ k }}</dt>
              <dd>{{ v }}</dd>
            </template>
          </dl>
          <p class="links">
            <a :href="directions(selected)" target="_blank" rel="noopener">規劃路線</a>
            <a :href="googleMaps(selected)" target="_blank" rel="noopener">在 Google 地圖開啟</a>
          </p>
          <p class="detail-source">資料來源：{{ selected.source }}</p>
        </section>
      </div>
    </div>

    <p class="source">
      <template v-if="sources.gov">資料來源：{{ sources.gov }}，經本站整理。</template>
      <template v-if="sources.osm"
        >{{ sources.osm }}的資料來自 OpenStreetMap 貢獻者，以 ODbL 授權。</template
      >
      距離是直線距離。
    </p>
  </div>
</template>

<style scoped>
.legend {
  position: absolute;
  top: 0.75rem;
  left: 0.75rem;
  z-index: 2;
  width: 15rem;
  max-width: calc(100% - 4.5rem);
  padding: 0.5rem 0.75rem;
  border-radius: 0.625rem;
  background: color-mix(in srgb, var(--surface, #fff) 92%, transparent);
  box-shadow: 0 0.125rem 0.75rem rgb(0 0 0 / 0.18);
  font-size: 0.8125rem;
  pointer-events: none;
}
.legend-title {
  margin: 0 0 0.25rem;
  font-size: 0.75rem;
  color: var(--text-muted, #64748b);
}
.legend ul {
  margin: 0;
  padding: 0;
  list-style: none;
  display: grid;
  gap: 0.25rem;
}
.legend li {
  display: grid;
  grid-template-columns: 5.5em 1fr auto;
  align-items: center;
  gap: 0.5rem;
}
.lname {
  display: flex;
  align-items: center;
  gap: 0.375rem;
  white-space: nowrap;
  overflow: hidden;
}
.ldot {
  flex: none;
  width: 0.625rem;
  height: 0.625rem;
  border-radius: 50%;
}
.lbar {
  height: 0.375rem;
  border-radius: 0.25rem;
  background: color-mix(in srgb, currentColor 10%, transparent);
  overflow: hidden;
}
.lbar span {
  display: block;
  height: 100%;
  border-radius: inherit;
  transition: width 0.45s cubic-bezier(0.22, 1, 0.36, 1);
}
.lnum {
  font-variant-numeric: tabular-nums;
  text-align: right;
  min-width: 3em;
}
.lbar.wait span {
  width: 40%;
  opacity: 0.6;
  animation: lbar-wait 1.1s ease-in-out infinite alternate;
}
@keyframes lbar-wait {
  from {
    transform: translateX(-60%);
  }
  to {
    transform: translateX(200%);
  }
}
.cat-busy {
  flex: none;
  width: 0.875rem;
  height: 0.875rem;
  margin-left: auto;
  border: 0.125rem solid currentColor;
  border-right-color: transparent;
  border-radius: 50%;
  opacity: 0.7;
  animation: cat-spin 0.7s linear infinite;
}
@keyframes cat-spin {
  to {
    transform: rotate(360deg);
  }
}
@media (prefers-reduced-motion: reduce) {
  .lbar span {
    transition: none;
  }
  .lbar.wait span,
  .cat-busy {
    animation-duration: 3s;
  }
}
@media (max-width: 30em) {
  .legend {
    width: auto;
    font-size: 0.75rem;
  }
  .legend li {
    grid-template-columns: auto auto;
  }
  .lbar {
    display: none;
  }
}
.page-title {
  flex-wrap: wrap;
}
.page-title > h1 {
  white-space: nowrap;
}
.tools {
  flex-wrap: wrap;
  justify-content: flex-end;
}
.search {
  display: inline-flex;
  align-items: center;
  gap: 0.3rem;
  height: 2.25rem;
  padding: 0 0.6rem;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--surface);
}
.search:focus-within {
  outline: 2px solid var(--focus);
  outline-offset: 1px;
}
.search .mi {
  color: var(--text-muted);
  font-size: 1.1rem;
}
.search input {
  width: 13em;
  border: 0;
  background: transparent;
  color: var(--text-primary);
  font: inherit;
  outline: none;
}
.locate {
  display: inline-flex;
  align-items: center;
  gap: 0.3rem;
  height: 2.25rem;
  padding: 0 0.75rem;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--surface);
  color: var(--text-primary);
  font: inherit;
  cursor: pointer;
}
.locate .mi {
  font-size: 1.1rem;
}
.notice,
.source {
  max-width: 40em;
  color: var(--text-muted);
}
.source {
  margin-top: var(--font-m);
  font-size: var(--font-s);
}
.layout {
  display: grid;
  grid-template-columns: 24rem minmax(0, 1fr);
  gap: var(--font-m);
  height: calc(100vh - var(--header-h) - 3.2rem - var(--font-m) * 3);
  min-height: 30rem;
}
.side {
  display: flex;
  flex-direction: column;
  gap: var(--font-m);
  min-height: 0;
  overflow-y: auto;
  padding-right: 0.25rem;
  scrollbar-width: thin;
}
.panel {
  flex-shrink: 0;
  padding: var(--font-ms) var(--font-m);
}
.panel h2 {
  margin: 0 0 0.5rem;
  font-size: var(--font-ms);
  font-weight: 700;
}
fieldset {
  margin: 0 0 0.6rem;
  padding: 0;
  border: 0;
}
legend {
  padding: 0;
  margin-bottom: 0.25rem;
  color: var(--text-muted);
  font-size: var(--font-s);
}
fieldset ul {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 0.25rem;
  margin: 0;
  padding: 0;
  list-style: none;
}
.cat {
  display: flex;
  align-items: center;
  gap: 0.3rem;
  min-height: 2rem;
  padding: 0.15rem 0.3rem;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  cursor: pointer;
}
.cat:has(input:checked) {
  border-color: var(--accent);
  background: var(--surface-muted);
}
.cat:has(input:focus-visible) {
  outline: 2px solid var(--focus);
  outline-offset: 1px;
}
.cat input {
  position: absolute;
  opacity: 0;
  width: 1px;
  height: 1px;
}
.dot {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  width: 1.6rem;
  height: 1.6rem;
  border-radius: 50%;
  color: #ffffff;
  font-size: 1rem;
}
.cat:not(:has(input:checked)) .dot {
  background: var(--button-muted) !important;
  color: var(--text-secondary);
}
.cat .dot {
  width: 1.35rem;
  height: 1.35rem;
  font-size: 0.85rem;
}
.dot.small {
  width: 1.4rem;
  height: 1.4rem;
  font-size: 0.85rem;
}
.cat-name {
  flex: 1;
  min-width: 0;
  font-size: var(--font-s);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.quick {
  display: flex;
  flex-wrap: wrap;
  gap: 0.3rem;
  margin-bottom: 0.6rem;
}
.quick button {
  padding: 0.15rem 0.6rem;
  border: 1px solid var(--border);
  border-radius: 1rem;
  background: var(--surface);
  color: var(--text-primary);
  font: inherit;
  font-size: var(--font-s);
  cursor: pointer;
}
.quick button:hover {
  border-color: var(--accent);
}
.hint {
  margin: 0;
  color: var(--text-muted);
  font-size: var(--font-ms);
}
.near {
  min-height: 12rem;
}
.near-list {
  margin: 0;
  padding: 0;
  list-style: none;
}
.near-list li + li {
  border-top: 1px solid var(--border);
}
.near-list button {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr);
  column-gap: 0.5rem;
  width: 100%;
  padding: 0.45rem 0.25rem;
  border: 0;
  background: transparent;
  color: var(--text-primary);
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.near-list button:hover {
  background: var(--surface-muted);
}
.near-list .dot {
  grid-row: span 2;
  align-self: center;
}
.near-name {
  font-size: var(--font-ms);
  overflow-wrap: anywhere;
}
.near-meta {
  color: var(--text-muted);
  font-size: var(--font-s);
}
.map-area {
  position: relative;
  overflow: hidden;
  border-radius: var(--radius);
  background: var(--surface);
}
.map {
  position: absolute;
  inset: 0;
}
.detail {
  position: absolute;
  left: 0.75rem;
  bottom: 0.75rem;
  width: min(24rem, calc(100% - 1.5rem));
  max-height: calc(100% - 1.5rem);
  overflow-y: auto;
  padding: var(--font-ms) var(--font-m);
  border-radius: var(--radius);
  background: var(--surface);
  box-shadow: 0 0.125rem 0.75rem rgb(0 0 0 / 30%);
}
.detail:focus {
  outline: 2px solid var(--focus);
  outline-offset: 1px;
}
.detail header {
  display: flex;
  align-items: flex-start;
  gap: 0.6rem;
}
.detail header > div {
  flex: 1;
  min-width: 0;
}
.detail h2 {
  margin: 0;
  font-size: var(--font-m);
  font-weight: 700;
  overflow-wrap: anywhere;
}
.detail-cat,
.detail-source {
  margin: 0;
  color: var(--text-muted);
  font-size: var(--font-s);
}
.close {
  border: 0;
  background: transparent;
  color: var(--text-muted);
  cursor: pointer;
}
.address {
  margin: 0.5rem 0 0;
  font-size: var(--font-ms);
}
.detail dl {
  display: grid;
  grid-template-columns: auto 1fr;
  gap: 0.3rem 0.8rem;
  margin: 0.6rem 0 0;
  font-size: var(--font-ms);
}
.detail dt {
  color: var(--text-secondary);
}
.detail dd {
  margin: 0;
  overflow-wrap: anywhere;
}
.links {
  display: flex;
  flex-wrap: wrap;
  gap: 0.4rem 1rem;
  margin: 0.7rem 0 0.4rem;
  font-size: var(--font-ms);
}
.ph {
  border-radius: var(--radius);
  background: var(--surface-muted);
}
.ph.cats {
  height: 30rem;
}
@media (min-width: 47.5em) and (max-width: 80em) {
  .layout {
    grid-template-columns: 17rem minmax(0, 1fr);
  }
  fieldset ul {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
@media (max-width: 47.4375em) {
  .layout {
    grid-template-columns: minmax(0, 1fr);
    height: auto;
  }
  .map-area {
    order: -1;
    height: 62vh;
    min-height: 20rem;
  }
  .side {
    overflow: visible;
    padding: 0;
  }
  .search {
    flex: 1;
  }
  .search input {
    width: 100%;
  }
}
</style>
