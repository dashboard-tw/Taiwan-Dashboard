// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import Supercluster, { type PointFeature } from 'supercluster'
import { describe, expect, it } from 'vitest'
import { descendantOrigins, featureKey, type PointProps } from './placeCluster'

function points(): PointFeature<PointProps>[] {
  const out: PointFeature<PointProps>[] = []
  for (let i = 0; i < 40; i++)
    out.push({
      type: 'Feature',
      geometry: {
        type: 'Point',
        coordinates: [121.5 + (i % 8) * 0.01, 25 + Math.floor(i / 8) * 0.01],
      },
      properties: { id: `p${i}`, c: 'toilet' },
    })
  return out
}

describe('descendantOrigins', () => {
  it('maps every split item back to the cluster it came from', () => {
    const index = new Supercluster<PointProps>({ radius: 46, maxZoom: 14 })
    index.load(points())
    const world: GeoJSON.BBox = [-180, -85, 180, 85]
    const before = index.getClusters(world, 9)
    const after = index.getClusters(world, 13)
    expect(before.length).toBeLessThan(after.length)
    const origins = descendantOrigins(index, before, new Set(after.map(featureKey)))
    expect(origins.size).toBe(after.length)
    const starts = new Set(before.map((f) => f.geometry.coordinates.join(',')))
    for (const p of origins.values()) expect(starts.has(p.join(','))).toBe(true)
  })
})
