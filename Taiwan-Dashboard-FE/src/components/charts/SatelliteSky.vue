<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import * as maplibregl from 'maplibre-gl'
import type { GeoJSONSource, Map as MapLibreMap } from 'maplibre-gl'
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { applyBasemapTheme, worldStyle } from '../../lib/basemap'
import { ISS, TAIWAN_OWNER, displayName, splitDateline } from '../../lib/satellites'
import { useSatSky } from '../../lib/useSatSky'
import { resolvedTheme } from '../../theme'

const props = defineProps<{ label: string }>()

const el = ref<HTMLDivElement | null>(null)
const { list, failed } = useSatSky()
let map: MapLibreMap | null = null
let loaded = false

function kind(norad: number, owner: string) {
  if (norad === ISS) return 'iss'
  if (owner === TAIWAN_OWNER) return 'tw'
  return 'other'
}

function draw() {
  if (!map || !loaded || !list.value) return
  const pts = list.value.map((s) => ({
    type: 'Feature' as const,
    geometry: { type: 'Point' as const, coordinates: [s.lon, s.lat] },
    properties: {
      kind: kind(s.norad, s.owner),
      name: displayName(s.name),
      elevation: s.elevation,
    },
  }))
  const lines = list.value
    .filter((s) => kind(s.norad, s.owner) !== 'other')
    .flatMap((s) =>
      splitDateline(s.track).map((seg) => ({
        type: 'Feature' as const,
        geometry: { type: 'LineString' as const, coordinates: seg },
        properties: { kind: kind(s.norad, s.owner) },
      })),
    )
  ;(map.getSource('sats') as GeoJSONSource).setData({ type: 'FeatureCollection', features: pts })
  ;(map.getSource('tracks') as GeoJSONSource).setData({
    type: 'FeatureCollection',
    features: lines,
  })
}

const COLOR: maplibregl.ExpressionSpecification = [
  'match',
  ['get', 'kind'],
  'iss',
  '#ef4444',
  'tw',
  '#16a34a',
  '#3b82f6',
]

onMounted(() => {
  map = new maplibregl.Map({
    container: el.value!,
    style: worldStyle(),
    bounds: [
      [100, 5],
      [142, 42],
    ],
    fitBoundsOptions: { padding: 4 },
    minZoom: 2,
    maxZoom: 8,
    dragRotate: false,
    pitchWithRotate: false,
    attributionControl: { compact: true },
    locale: { 'AttributionControl.ToggleAttribution': '資料來源' },
  })
  map.on('style.load', () => {
    const m = map!
    m.addSource('tracks', { type: 'geojson', data: { type: 'FeatureCollection', features: [] } })
    m.addSource('sats', { type: 'geojson', data: { type: 'FeatureCollection', features: [] } })
    m.addLayer({
      id: 'tracks',
      type: 'line',
      source: 'tracks',
      paint: {
        'line-color': COLOR,
        'line-width': 1.6,
        'line-dasharray': [2, 2],
        'line-opacity': 0.7,
      },
    })
    m.addLayer({
      id: 'sats',
      type: 'circle',
      source: 'sats',
      paint: {
        'circle-color': COLOR,
        'circle-radius': ['match', ['get', 'kind'], 'other', 2.5, 5.5],
        'circle-opacity': ['match', ['get', 'kind'], 'other', 0.7, 1],
        'circle-stroke-color': '#ffffff',
        'circle-stroke-width': ['match', ['get', 'kind'], 'other', 0, 1.5],
      },
    })
    m.addLayer({
      id: 'sat-names',
      type: 'symbol',
      source: 'sats',
      filter: ['!=', ['get', 'kind'], 'other'],
      layout: {
        'text-field': ['get', 'name'],
        'text-font': ['Noto Sans Regular'],
        'text-size': 12,
        'text-offset': [0, 1.1],
        'text-anchor': 'top',
      },
      paint: { 'text-color': COLOR, 'text-halo-color': '#ffffff', 'text-halo-width': 1.5 },
    })
    const popup = new maplibregl.Popup({ closeButton: false, closeOnClick: false })
    m.on('mousemove', 'sats', (e) => {
      const f = e.features?.[0]
      if (!f) return
      m.getCanvas().style.cursor = 'pointer'
      popup
        .setLngLat(e.lngLat)
        .setText(`${f.properties.name}　仰角 ${f.properties.elevation} 度`)
        .addTo(m)
    })
    m.on('mouseleave', 'sats', () => {
      m.getCanvas().style.cursor = ''
      popup.remove()
    })
    loaded = true
    draw()
  })
})

watch(list, draw)
watch(resolvedTheme, () => map && loaded && applyBasemapTheme(map))

onBeforeUnmount(() => {
  map?.remove()
  map = null
})
</script>

<template>
  <div class="sat-sky">
    <div ref="el" class="map" role="img" :aria-label="`${props.label}地圖`"></div>
    <p v-if="failed && !list" class="state">暫時無法取得資料</p>
    <p class="legend" aria-hidden="true">
      <span><i style="background: #ef4444"></i>國際太空站</span>
      <span><i style="background: #16a34a"></i>臺灣的衛星</span>
      <span><i style="background: #3b82f6"></i>其他</span>
    </p>
  </div>
</template>

<style scoped>
.sat-sky {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 4px;
  height: 100%;
}
.map {
  flex: 1;
  min-height: 0;
  border-radius: var(--radius-s, 6px);
  overflow: hidden;
}
.state {
  position: absolute;
  inset: 0;
  display: grid;
  place-items: center;
  margin: 0;
  color: var(--text-muted);
}
.legend {
  display: flex;
  flex-wrap: wrap;
  gap: 2px 12px;
  margin: 0;
  color: var(--text-muted);
  font-size: var(--font-s);
}
.legend i {
  display: inline-block;
  width: 0.6em;
  height: 0.6em;
  margin-right: 4px;
  border-radius: 50%;
}
</style>
