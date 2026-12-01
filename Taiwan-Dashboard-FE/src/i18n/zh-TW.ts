// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

export default {
  site: {
    name: 'dashboard.tw',
    title: '臺灣儀表板',
    nameEn: 'Taiwan Dashboard',
    tagline: '臺灣儀表板',
    unofficialNotice:
      '本站為雲際科技工作室的公益專案，不隸屬於任何政府機關。資料來自政府開放資料。',
  },
  nav: {
    main: '主要導覽',
    menu: '選單',
    home: '首頁',
    about: '關於',
  },
  header: {
    overview: '儀表板總覽',
    mapMode: '地圖模式',
    api: '開放資料 API',
    showcase: '應用活化',
  },
  sidebar: {
    label: '儀表板選單',
    public: '公共儀表板',
    home: '首頁總覽',
    counties: '縣市總覽',
    library: '元件庫',
    mapdata: '圖資',
    typhoons: '歷次颱風',
    collapse: '收合選單',
    expand: '展開選單',
  },
  theme: {
    label: '深淺色',
    system: '跟隨系統',
    light: '淺色',
    dark: '深色',
  },
  footer: {
    sources: '資料來源與授權',
    apiDocs: '開放資料 API',
    apps: '應用活化',
    privacy: '隱私權政策',
    terms: '使用條款',
  },
  home: {
    title: '全臺各縣市的即時資訊',
    mapLabel: '{topic}縣市地圖',
    ranking: '縣市排名',
    rankingOf: '縣市排名（{topic}）',
    noCountyData: '電力資料沒有縣市資訊。',
    viewCounty: '查看{county}',
    viewDashboard: '前往{topic}儀表板',
    noData: '沒有資料',
  },
  summary: {
    aqi: '各縣市平均 AQI',
    aqiHighest: '最高：{name} {value}',
    water: '主要水庫平均蓄水率',
    waterLowest: '最低：{name} {value}%',
    power: '目前總發電量',
    renewable: '再生能源 {value}%',
    reserve: '備轉容量率 {value}%（{date}，非即時）',
  },
  county: {
    title: '{county}總覽',
    notFound: '找不到這個縣市',
    powerNational: '電力資料目前只有全國數據',
  },
  topic: {
    national: '全國',
    countyTitle: '{county}{topic}',
    nationalTitle: '全國{topic}',
    cards: '卡片',
    map: '地圖',
    mapComing: '地圖模式即將推出。',
    share: '分享',
    copied: '已複製網址',
    selectCounty: '選擇縣市',
  },
  component: {
    history: '歷史趨勢',
    about: '說明',
    useCase: '使用情境',
    sources: '資料來源與授權',
    api: 'API',
    embed: '嵌入',
    downloadCsv: '下載 CSV',
    notFound: '找不到這個元件',
  },
  notFound: {
    title: '找不到這個頁面',
    back: '回首頁',
  },
}
