// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { getJson } from './client'

export interface PlaceCategory {
  id: string
  name: string
  group: string
  source: string
  dataset: string
  count: number
}

export interface PlacePoints {
  ids: string[]
  coords: number[]
}

export interface NearPlace {
  category: string
  id: string
  name: string
  lon: number
  lat: number
  distance: number
}

export interface PlaceDetail {
  category: string
  id: string
  name: string
  address?: string
  lon: number
  lat: number
  rows: [string, string][]
  source: string
}

export async function getPlaceCategories(): Promise<PlaceCategory[]> {
  return (await getJson<PlaceCategory[]>('/places', { cache: 'default' })).data
}

export async function getPlacePoints(category: string, version = 0): Promise<PlacePoints> {
  return (
    await getJson<PlacePoints>(`/places/${encodeURIComponent(category)}?v=${version}`, {
      cache: 'default',
    })
  ).data
}

export async function getPlaceDetail(category: string, id: string): Promise<PlaceDetail> {
  return (
    await getJson<PlaceDetail>(
      `/places/${encodeURIComponent(category)}/${encodeURIComponent(id)}`,
      { cache: 'default' },
    )
  ).data
}

export async function getNearbyPlaces(
  lat: number,
  lon: number,
  categories: string[],
  q = '',
  signal?: AbortSignal,
): Promise<NearPlace[]> {
  return (
    await getJson<NearPlace[]>('/places/nearby', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ lat, lon, categories, q }),
      signal,
    })
  ).data
}

export function distanceText(m: number): string {
  if (m < 1000) return `${Math.max(10, Math.round(m / 10) * 10)} 公尺`
  return `${(m / 1000).toFixed(m < 10000 ? 1 : 0)} 公里`
}
