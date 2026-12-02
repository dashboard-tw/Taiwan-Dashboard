// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

export interface CompareGroup {
  title: string
  items: { slug: string; name: string }[]
}

export const COMPARE_GROUPS: CompareGroup[] = [
  {
    title: '人口',
    items: [
      { slug: 'population-by-county', name: '人口' },
      { slug: 'population-density', name: '人口密度' },
      { slug: 'birth-rate-by-county', name: '出生率' },
      { slug: 'aging-index-by-county', name: '老化指數' },
    ],
  },
  {
    title: '經濟與居住',
    items: [
      { slug: 'income-by-county', name: '所得' },
      { slug: 'unemp-by-county', name: '失業率' },
      { slug: 'housing-price-by-county', name: '房價' },
      { slug: 'residential-power-per-household', name: '每戶住宅用電' },
    ],
  },
  {
    title: '安全',
    items: [
      { slug: 'crime-rate', name: '每十萬人刑案發生率' },
      { slug: 'accident-a1-rate', name: '每十萬人交通事故死亡' },
      { slug: 'dv-by-county', name: '家暴通報率' },
      { slug: 'dui-rate-by-county', name: '每萬人取締酒駕' },
    ],
  },
  {
    title: '醫療與照顧',
    items: [
      { slug: 'medical-per-10k', name: '每萬人醫療院所' },
      { slug: 'ltc-by-county', name: '長照據點' },
      { slug: 'childcare-by-county', name: '托嬰中心' },
      { slug: 'elder-home-per-1k-elderly', name: '每千名長者機構收容' },
      { slug: 'ems-rate-by-county', name: '每千人救護出勤' },
    ],
  },
  {
    title: '教育',
    items: [
      { slug: 'class-size', name: '平均每班學生數' },
      { slug: 'library-by-county', name: '公共圖書館' },
      { slug: 'kindergarten-public-share', name: '公共幼兒園比例' },
      { slug: 'library-loans-per-person', name: '每人借閱冊數' },
    ],
  },
  {
    title: '環境與交通',
    items: [
      { slug: 'pm25-by-county', name: 'PM2.5 濃度' },
      { slug: 'waste-per-capita', name: '每人每日垃圾量' },
      { slug: 'recycling-per-capita', name: '每人資源回收量' },
      { slug: 'bus-stop-by-county', name: '公車站密度' },
    ],
  },
]
