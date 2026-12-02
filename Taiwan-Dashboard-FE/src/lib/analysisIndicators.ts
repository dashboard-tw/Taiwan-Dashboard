// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

export interface AnalysisIndicator {
  slug: string
  name: string
  group: string
}

export interface AnalysisPair {
  x: string
  y: string
  title: string
}

export const ANALYSIS_GROUPS = [
  '人口',
  '經濟與居住',
  '安全',
  '醫療與照顧',
  '教育',
  '環境',
  '交通',
  '用電',
] as const

export const ANALYSIS_INDICATORS: AnalysisIndicator[] = [
  { slug: 'population-density', name: '人口密度', group: '人口' },
  { slug: 'population-by-county', name: '人口數', group: '人口' },
  { slug: 'birth-rate-by-county', name: '出生率', group: '人口' },
  { slug: 'death-rate-by-county', name: '死亡率', group: '人口' },
  { slug: 'turnout-by-county', name: '總統選舉投票率', group: '人口' },
  { slug: 'aging-index-by-county', name: '老化指數', group: '人口' },
  { slug: 'marriage-rate-by-county', name: '粗結婚率', group: '人口' },
  { slug: 'indigenous-share-by-county', name: '原住民人口比例', group: '人口' },

  { slug: 'income-by-county', name: '平均所得', group: '經濟與居住' },
  { slug: 'labor-insurance-wage-by-county', name: '平均投保薪資', group: '經濟與居住' },
  { slug: 'housing-price-by-county', name: '房價', group: '經濟與居住' },
  { slug: 'unemp-by-county', name: '失業率', group: '經濟與居住' },
  { slug: 'labor-violation-by-county', name: '每萬家違反勞動法令件數', group: '經濟與居住' },
  { slug: 'migrant-per-1k', name: '每千人移工數', group: '經濟與居住' },
  { slug: 'invoice-big-prize-by-county', name: '每十萬人發票大獎', group: '經濟與居住' },

  { slug: 'crime-rate', name: '刑案發生率', group: '安全' },
  { slug: 'accident-a1-rate', name: '交通事故死亡率', group: '安全' },
  { slug: 'dv-by-county', name: '家暴通報率', group: '安全' },
  { slug: 'child-protection-by-county', name: '兒少保護通報率', group: '安全' },
  { slug: 'dui-rate-by-county', name: '每萬人取締酒駕', group: '安全' },

  { slug: 'medical-per-10k', name: '每萬人醫療院所', group: '醫療與照顧' },
  { slug: 'cancer-rate-by-county', name: '癌症發生率', group: '醫療與照顧' },
  { slug: 'er-crowding-by-county', name: '急診壅塞比率', group: '醫療與照顧' },
  { slug: 'antibiotic-by-county', name: '診所抗生素使用率', group: '醫療與照顧' },
  { slug: 'hospice-by-county', name: '安寧緩和醫療比率', group: '醫療與照顧' },
  { slug: 'ili-by-county', name: '類流感就診比例', group: '醫療與照顧' },
  { slug: 'toilet-accessible', name: '每十萬人無障礙廁所', group: '醫療與照顧' },
  { slug: 'tb-rate-by-county', name: '結核病發生率', group: '醫療與照顧' },
  { slug: 'ems-rate-by-county', name: '每千人救護出勤', group: '醫療與照顧' },
  { slug: 'elder-home-per-1k-elderly', name: '每千名長者機構收容', group: '醫療與照顧' },

  { slug: 'class-size', name: '平均每班學生數', group: '教育' },
  { slug: 'cram-per-students', name: '每千名學生補習班數', group: '教育' },
  { slug: 'kindergarten-public-share', name: '公共幼兒園比例', group: '教育' },
  { slug: 'library-loans-per-person', name: '每人借閱冊數', group: '教育' },

  { slug: 'pm25-by-county', name: 'PM2.5 濃度', group: '環境' },
  { slug: 'aqi-by-county', name: '空氣品質指標', group: '環境' },
  { slug: 'waste-per-capita', name: '每人每日垃圾量', group: '環境' },
  { slug: 'river-quality-by-county', name: '河川污染指數', group: '環境' },
  { slug: 'temp-by-county', name: '目前氣溫', group: '環境' },
  { slug: 'rain-vs-normal', name: '今年雨量與平年比', group: '環境' },
  { slug: 'reservoir-by-county', name: '水庫蓄水率', group: '環境' },
  { slug: 'recycling-per-capita', name: '每人資源回收量', group: '環境' },
  { slug: 'water-use-by-county', name: '每人每日生活用水', group: '環境' },
  { slug: 'aqi-over100-by-county', name: '空品不良比率', group: '環境' },
  { slug: 'pollution-complaint-rate', name: '每萬人公害陳情', group: '環境' },

  { slug: 'bus-stop-by-county', name: '每萬人公車站', group: '交通' },
  { slug: 'motorcycles-per-1000', name: '每千人機車數', group: '交通' },
  { slug: 'cars-per-1000', name: '每千人汽車數', group: '交通' },
  { slug: 'telecom-5g-per-capita', name: '每萬人 5G 基地臺', group: '交通' },
  { slug: 'freeway-speed-by-county', name: '國道平均車速', group: '交通' },

  { slug: 'residential-power-per-household', name: '每戶住宅用電', group: '用電' },
  { slug: 'solar-density-county', name: '太陽光電設置密度', group: '用電' },
]

export const ANALYSIS_PAIRS: AnalysisPair[] = [
  { x: 'income-by-county', y: 'housing-price-by-county', title: '所得高的縣市，房價也比較高嗎？' },
  {
    x: 'population-density',
    y: 'bus-stop-by-county',
    title: '人越密集的縣市，公車站也比較多嗎？',
  },
  { x: 'income-by-county', y: 'birth-rate-by-county', title: '所得高的縣市，出生率也比較高嗎？' },
  {
    x: 'pm25-by-county',
    y: 'waste-per-capita',
    title: 'PM2.5 高的縣市，每人垃圾量也比較多嗎？',
  },
  { x: 'population-density', y: 'crime-rate', title: '人越密集的縣市，刑案也比較多嗎？' },
  {
    x: 'income-by-county',
    y: 'residential-power-per-household',
    title: '所得高的縣市，家裡用電也比較多嗎？',
  },
  { x: 'medical-per-10k', y: 'death-rate-by-county', title: '醫療院所多的縣市，死亡率比較低嗎？' },
  { x: 'aging-index-by-county', y: 'medical-per-10k', title: '越老化的縣市，醫療院所也比較多嗎？' },
  {
    x: 'income-by-county',
    y: 'recycling-per-capita',
    title: '所得高的縣市，資源回收也做得比較多嗎？',
  },
  {
    x: 'population-density',
    y: 'accident-a1-rate',
    title: '人越密集的縣市，交通事故死亡比較少嗎？',
  },
  { x: 'bus-stop-by-county', y: 'motorcycles-per-1000', title: '公車站多的縣市，機車就比較少嗎？' },
  { x: 'income-by-county', y: 'cram-per-students', title: '所得高的縣市，補習班也比較多嗎？' },
  {
    x: 'aging-index-by-county',
    y: 'ems-rate-by-county',
    title: '越老化的縣市，救護車也出動得比較多嗎？',
  },
  {
    x: 'income-by-county',
    y: 'library-loans-per-person',
    title: '所得高的縣市，圖書館借書也比較多嗎？',
  },
]

export const DEFAULT_PAIR = ANALYSIS_PAIRS[0]!

const bySlug = new Map(ANALYSIS_INDICATORS.map((i) => [i.slug, i]))

export function findIndicator(slug: string): AnalysisIndicator | undefined {
  return bySlug.get(slug)
}

export function groupedIndicators(): { group: string; items: AnalysisIndicator[] }[] {
  return ANALYSIS_GROUPS.map((group) => ({
    group,
    items: ANALYSIS_INDICATORS.filter((i) => i.group === group),
  }))
}
