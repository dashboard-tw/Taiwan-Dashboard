// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import type { Nearby } from '../api/client'
import { formatObserved } from './format'

export interface Tip {
  icon: string
  title: string
  text: string
  level: 'info' | 'warn' | 'alert'
}

const HEALTH: Record<string, { icon: string; title: string; text: string }> = {
  cold: { icon: 'ac_unit', title: '低溫', text: '注意保暖，長輩與心血管疾病患者要特別小心。' },
  heat: { icon: 'local_fire_department', title: '高溫', text: '避免長時間曝曬，多補充水分。' },
  temp_diff: {
    icon: 'device_thermostat',
    title: '日夜溫差大',
    text: '早晚加件外套，注意調整衣物。',
  },
}

function healthLevel(level: string): Tip['level'] {
  if (level.includes('危險')) return 'alert'
  if (level.includes('警戒')) return 'warn'
  return 'info'
}

function periodLabel(iso: string): string {
  const t = formatObserved(iso)
  return /^\d{2}:\d{2}$/.test(t) ? `今天 ${t}` : t
}

export function nearbyTips(n: Nearby): Tip[] {
  const tips: Tip[] = []

  for (const w of n.warnings) {
    tips.push({
      icon: 'campaign',
      title: w,
      text: '中央氣象署已發布，留意最新消息。',
      level: 'alert',
    })
  }

  const rainy = n.forecast.find((f) => (f.rain_chance_pct ?? 0) >= 60)
  if (rainy) {
    tips.push({
      icon: 'umbrella',
      title: `降雨機率 ${rainy.rain_chance_pct}%`,
      text: `${periodLabel(rainy.starts_at)} 起可能下雨，出門記得帶傘。`,
      level: (rainy.rain_chance_pct ?? 0) >= 80 ? 'warn' : 'info',
    })
  }

  for (const h of n.health) {
    const d = HEALTH[h.kind]
    if (!d) continue
    tips.push({
      icon: d.icon,
      title: `${d.title}・${h.level}`,
      text: d.text,
      level: healthLevel(h.level),
    })
  }

  const aqi = n.aqi?.aqi ?? null
  if (aqi !== null && aqi > 100) {
    tips.push({
      icon: 'masks',
      title: `空氣品質 AQI ${aqi}`,
      text:
        aqi > 150
          ? '一般民眾也應減少戶外活動，外出可戴口罩。'
          : '敏感族群應減少戶外活動，外出可戴口罩。',
      level: aqi > 150 ? 'alert' : 'warn',
    })
  }

  const uvi = n.uv?.uvi ?? null
  if (uvi !== null && uvi >= 6) {
    tips.push({
      icon: 'wb_sunny',
      title: `紫外線指數 ${Math.round(uvi)}`,
      text: uvi >= 8 ? '避免 10 時到 14 時外出曝曬，做好防曬。' : '外出記得撐傘或擦防曬。',
      level: uvi >= 8 ? 'warn' : 'info',
    })
  }

  if (n.flood.flooded.length) {
    const deepest = Math.max(...n.flood.flooded.map((f) => f.depth_cm))
    tips.push({
      icon: 'flood',
      title: `附近 ${n.flood.flooded.length} 處積水`,
      text: `最深約 ${deepest} 公分，避開低窪路段與地下道。`,
      level: deepest >= 30 ? 'alert' : 'warn',
    })
  }

  for (const o of n.outages.slice(0, 2)) {
    if (o.kind === 'water') {
      const now = Date.now()
      const started = o.starts_at ? Date.parse(o.starts_at) <= now : false
      tips.push({
        icon: 'water_drop',
        title: started ? '停水中' : '即將停水',
        text: started
          ? `${o.area}。${o.ends_at ? `預計 ${formatObserved(o.ends_at)} 恢復。` : ''}`
          : `${o.area}。${o.starts_at ? `${periodLabel(o.starts_at)} 開始，` : ''}記得先儲水。`,
        level: started ? 'warn' : 'info',
      })
    } else {
      tips.push({
        icon: 'power_off',
        title: '停電中',
        text: `${o.area}。${o.expected_restore ? `預計 ${o.expected_restore} 恢復。` : ''}`,
        level: 'warn',
      })
    }
  }

  const order = { alert: 0, warn: 1, info: 2 }
  return tips.sort((a, b) => order[a.level] - order[b.level])
}
