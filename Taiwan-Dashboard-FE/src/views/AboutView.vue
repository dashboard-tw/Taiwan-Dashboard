<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { usePageTitle } from '../composables/usePageTitle'
import IntroVideo from '../components/IntroVideo.vue'
import DocLayout from '../components/layout/DocLayout.vue'
import BrandIcon from '../components/BrandIcon.vue'
import { feedbackOpen } from '../lib/features'
import { partnerGroups } from '../lib/partners'
import { getPartners, type Partner } from '../api/partners'

type Section = 'site' | 'archive' | 'sources' | 'contact' | 'partners'
const props = defineProps<{ section?: Section }>()

const TITLES: Record<Section, string> = {
  site: '關於本站',
  archive: '本站保存的歷史紀錄',
  sources: '資料來源與授權',
  contact: '聯絡我們',
  partners: '合作夥伴',
}
const CARDS = [
  { to: '/about/site', title: '關於本站', desc: '這個網站在做什麼' },
  { to: '/about/archive', title: '歷史紀錄', desc: '官方只公布最新值的資料' },
  { to: '/about/sources', title: '資料來源與授權', desc: '每筆資料來自哪個機關' },
  { to: '/about/contact', title: '聯絡我們', desc: 'Email、Discord 和 LINE' },
  { to: '/about/partners', title: '合作夥伴', desc: '一起做這個網站的人' },
]
const partnerList = ref<Partner[] | null>(null)
const partnerError = ref(false)
const partners = computed(() => partnerGroups(partnerList.value ?? []))
watch(
  () => props.section,
  (s) => {
    if (s !== 'partners' || partnerList.value) return
    getPartners()
      .then((list) => (partnerList.value = list))
      .catch(() => (partnerError.value = true))
  },
  { immediate: true },
)

usePageTitle(() => (props.section ? TITLES[props.section] : '關於'))

const TAGLINE = '把政府開放資料整理成看得懂的圖表和地圖。'
const typed = ref(TAGLINE.length)
const typing = ref(false)
let typer: ReturnType<typeof setTimeout> | undefined
function typeTagline() {
  clearTimeout(typer)
  if (props.section || matchMedia('(prefers-reduced-motion: reduce)').matches) {
    typed.value = TAGLINE.length
    typing.value = false
    return
  }
  typed.value = 0
  typing.value = true
  const step = () => {
    typed.value++
    if (typed.value < TAGLINE.length) typer = setTimeout(step, 110)
    else typer = setTimeout(() => (typing.value = false), 1200)
  }
  typer = setTimeout(step, 500)
}
onMounted(typeTagline)
watch(() => props.section, typeTagline)
onBeforeUnmount(() => clearTimeout(typer))

const archive = [
  { name: '全國用電量與供電能力', official: '只有當天', since: '2026/10/22' },
  { name: '各機組發電量', official: '只有當下', since: '2026/10/21' },
  { name: '停電戶數', official: '只有當下', since: '2026/10/23' },
  { name: '水庫水情', official: '只有最新一筆', since: '2026/10/20' },
  { name: '河川水位', official: '只有最新一筆', since: '2026/9/17' },
  { name: '淹水感測器', official: '只有最新一筆', since: '2026/10/24' },
  { name: '空氣品質測站', official: '只有最新一小時', since: '2026/10/21' },
  { name: '氣象站與雨量站', official: '只有最新一筆', since: '2026/10/22' },
  { name: '國道路段車速', official: '只有當下', since: '2026/10/23' },
  { name: '臺鐵列車誤點', official: '只有當下', since: '2026/10/24' },
  { name: '地下水位', official: '只有最近一小時', since: '2026/12/2' },
]

const sources = [
  {
    name: '空氣品質指標（AQI）',
    agency: '環境部',
    url: 'https://data.gov.tw/dataset/40448',
    freq: '每小時',
  },
  {
    name: '紫外線即時監測資料',
    agency: '環境部（整合交通部中央氣象署測站）',
    url: 'https://data.moenv.gov.tw/dataset/detail/UV_S_01',
    freq: '每小時',
  },
  {
    name: '空氣品質預報資料',
    agency: '環境部',
    url: 'https://data.moenv.gov.tw/dataset/detail/AQF_P_01',
    freq: '每天三次',
  },
  {
    name: '水庫即時水情、水庫基本資料與每日營運狀況',
    agency: '經濟部水利署',
    url: 'https://data.gov.tw/dataset/45501',
    freq: '每小時/每天',
  },
  {
    name: '即時水位資料、河川水位測站站況（含警戒水位）',
    agency: '經濟部水利署',
    url: 'https://data.gov.tw/dataset/25768',
    freq: '每 10 分鐘/每天',
  },
  {
    name: '停水資訊',
    agency: '台灣自來水公司',
    url: 'https://data.gov.tw/dataset/6050',
    freq: '隨公告更新',
  },
  {
    name: '臺北市停水資訊（大臺北地區）',
    agency: '臺北自來水事業處',
    url: 'https://data.gov.tw/dataset/128236',
    freq: '隨公告更新',
  },
  {
    name: '電力維生管線災情資訊',
    agency: '台灣電力公司',
    url: 'https://data.gov.tw/dataset/44799',
    freq: '災害期間每小時',
  },
  {
    name: '自動氣象站與現在天氣觀測（氣溫、濕度、風）、今明 36 小時天氣預報',
    agency: '交通部中央氣象署',
    url: 'https://opendata.cwa.gov.tw/dataset/observation/O-A0001-001',
    freq: '每 10 分鐘至每 6 小時',
  },
  {
    name: 'WRF 數值預報（地圖上的風場流動）',
    agency: '交通部中央氣象署',
    url: 'https://opendata.cwa.gov.tw/dataset/mathematics/M-A0061-000',
    freq: '每 6 小時',
  },
  {
    name: '顯著有感地震報告、小區域有感地震報告',
    agency: '交通部中央氣象署',
    url: 'https://data.gov.tw/dataset/6068',
    freq: '有地震時',
  },
  {
    name: '颱風路徑、颱風警報、天氣警特報、自動雨量站雨量、雷達回波、衛星雲圖',
    agency: '交通部中央氣象署',
    url: 'https://opendata.cwa.gov.tw/dataset/warning/W-C0034-005',
    freq: '每 10 分鐘至每 3 小時',
  },
  {
    name: '向日葵衛星紅外線雲圖（Band 13，地圖上的動態雲圖）',
    agency: 'NASA GIBS（日本氣象廳向日葵衛星）',
    url: 'https://nasa-gibs.github.io/gibs-api-docs/',
    freq: '每 10 分鐘（約晚 1 小時）',
  },
  {
    name: '民生示警（土石流、淹水、淹水感測、道路封閉、水庫放流）',
    agency: '國家災害防救科技中心（彙整農村發展及水土保持署、水利署、公路局等）',
    url: 'https://alerts.ncdr.nat.gov.tw/',
    freq: '隨時',
  },
  {
    name: '天然災害停止上班及上課情形',
    agency: '行政院人事行政總處（資料來源：各縣市政府）',
    url: 'https://www.dgpa.gov.tw/typh/daily/nds.html',
    freq: '颱風期間隨時',
  },
  {
    name: '高速公路路段與即時路況',
    agency: '交通部高速公路局',
    url: 'https://tisvcloud.freeway.gov.tw/',
    freq: '每分鐘',
  },
  {
    name: 'A1 類道路交通事故',
    agency: '內政部警政署',
    url: 'https://data.gov.tw/dataset/12818',
    freq: '約每月',
  },
  {
    name: '健保特約醫事機構（醫院、診所、藥局）',
    agency: '衛生福利部中央健康保險署',
    url: 'https://data.gov.tw/dataset/39283',
    freq: '每天',
  },
  {
    name: '長照服務據點（ABC 據點）',
    agency: '衛生福利部',
    url: 'https://data.gov.tw/dataset/88270',
    freq: '每月',
  },
  {
    name: '避難收容處所、收容所開設通報',
    agency: '內政部消防署',
    url: 'https://data.gov.tw/dataset/77133',
    freq: '災害期間每 10 分鐘',
  },
  {
    name: '村里戶數、人口數按戶別及性別',
    agency: '內政部戶政司',
    url: 'https://data.gov.tw/dataset/14299',
    freq: '每年',
  },
  {
    name: '觀光景點、旅館民宿',
    agency: '交通部觀光署',
    url: 'https://data.gov.tw/dataset/7777',
    freq: '每天',
  },
  {
    name: '河川水質監測資料（河川污染指數）',
    agency: '環境部',
    url: 'https://data.moenv.gov.tw/dataset/detail/WQX_P_01',
    freq: '每月',
  },
  {
    name: '再生能源發電量',
    agency: '經濟部能源署',
    url: 'https://www.moeaea.gov.tw/',
    freq: '每月',
  },
  {
    name: '國民小學、國民中學、高級中等學校、大專校院名錄',
    agency: '教育部統計處',
    url: 'https://data.gov.tw/dataset/6087',
    freq: '每學年',
  },
  {
    name: '臺鐵與高鐵營運通阻、臺鐵列車即時位置、公共自行車（YouBike）站點與即時車位',
    agency: '交通部（TDX 運輸資料流通服務）',
    url: 'https://tdx.transportdata.tw/',
    freq: '每 5 至 20 分鐘',
  },
  {
    name: '各村(里)戶籍人口統計月報表（出生、死亡、結婚、離婚）',
    agency: '內政部戶政司',
    url: 'https://data.gov.tw/dataset/77140',
    freq: '每月',
  },
  {
    name: '社會福利機構（托嬰中心）',
    agency: '衛生福利部',
    url: 'https://data.gov.tw/dataset/165355',
    freq: '每月',
  },
  {
    name: '各縣市住宅、服務業及機關用電統計',
    agency: '台灣電力公司',
    url: 'https://data.gov.tw/dataset/29935',
    freq: '每月',
  },
  {
    name: '執行機關一般廢棄物產生量（垃圾與資源回收）',
    agency: '環境部',
    url: 'https://data.gov.tw/dataset/89040',
    freq: '每月',
  },
  {
    name: '農產品交易行情（果菜、花卉批發市場）',
    agency: '農業部',
    url: 'https://data.gov.tw/dataset/8066',
    freq: '每天',
  },
  {
    name: '邊境查驗不合格食品',
    agency: '衛生福利部食品藥物管理署',
    url: 'https://data.fda.gov.tw/',
    freq: '每天',
  },
  {
    name: '火災事件資料',
    agency: '內政部消防署',
    url: 'https://data.gov.tw/dataset/13764',
    freq: '每年',
  },
  {
    name: '不動產實價登錄（買賣、預售屋、租賃）',
    agency: '內政部',
    url: 'https://plvr.land.moi.gov.tw/DownloadOpenData',
    freq: '每季（每月 1、11、21 日補登錄）',
  },
  {
    name: '加油站服務資訊',
    agency: '台灣中油',
    url: 'https://data.gov.tw/dataset/6065',
    freq: '每天',
  },
  {
    name: '登革熱每日確定病例、健保門急診就診人次（類流感、腸病毒、新冠）',
    agency: '衛生福利部疾病管制署',
    url: 'https://data.cdc.gov.tw/',
    freq: '每天、每週',
  },
  {
    name: '消費者物價指數、人力資源調查失業率',
    agency: '行政院主計總處',
    url: 'https://data.gov.tw/dataset/6019',
    freq: '每月',
  },
  {
    name: '景氣指標及燈號',
    agency: '國家發展委員會',
    url: 'https://data.gov.tw/dataset/6099',
    freq: '每月',
  },
  {
    name: '綜稅綜合所得總額各縣市鄉鎮村里統計',
    agency: '財政部財政資訊中心',
    url: 'https://data.gov.tw/dataset/103066',
    freq: '每年',
  },
  {
    name: '動物認領養、公立動物收容所收容處理情形統計',
    agency: '農業部',
    url: 'https://data.gov.tw/dataset/85903',
    freq: '每天、每月',
  },
  {
    name: '土石流及大規模崩塌警戒',
    agency: '農業部農村發展及水土保持署',
    url: 'https://data.gov.tw/dataset/148402',
    freq: '每 10 分鐘',
  },
  {
    name: '淹水深度感測器',
    agency: '經濟部水利署',
    url: 'https://data.gov.tw/dataset/142980',
    freq: '每小時',
  },
  {
    name: '家禽交易行情（雞蛋、白肉雞）、毛豬交易行情',
    agency: '農業部畜牧司',
    url: 'https://data.gov.tw/dataset/7536',
    freq: '每天',
  },
  {
    name: '電動車充電站與即時狀態',
    agency: '交通部（TDX 運輸資料流通服務）',
    url: 'https://tdx.transportdata.tw/',
    freq: '每天、每 30 分鐘',
  },
  {
    name: '機場航班動態',
    agency: '交通部（TDX 運輸資料流通服務）',
    url: 'https://tdx.transportdata.tw/',
    freq: '每 10 分鐘',
  },
  {
    name: '汽柴油參考牌價',
    agency: '台灣中油',
    url: 'https://vipmbr.cpc.com.tw/cpcstn/listpricewebservice.asmx',
    freq: '每週',
  },
  {
    name: '各機組發電量即時資訊',
    agency: '台灣電力公司',
    url: 'https://data.gov.tw/dataset/8931',
    freq: '每 10 分鐘',
  },
  {
    name: '今日區域別用電情況',
    agency: '台灣電力公司',
    url: 'https://data.gov.tw/dataset/162596',
    freq: '每 10 分鐘',
  },
  {
    name: '今日系統供需狀況',
    agency: '台灣電力公司',
    url: 'https://data.gov.tw/dataset/162595',
    freq: '每 10 分鐘',
  },
  {
    name: '過去電力供需資訊、未來二個月電力供需預估',
    agency: '台灣電力公司',
    url: 'https://data.gov.tw/dataset/19995',
    freq: '每月/約每 10 天',
  },
  {
    name: '枯旱預警通報',
    agency: '經濟部水利署',
    url: 'https://data.gov.tw/dataset/36695',
    freq: '不定期',
  },
  {
    name: '自來水生活用水量',
    agency: '經濟部水利署',
    url: 'https://data.gov.tw/dataset/8316',
    freq: '每年',
  },
  {
    name: '自來水供水普及率',
    agency: '經濟部水利署',
    url: 'https://data.gov.tw/dataset/8989',
    freq: '每年',
  },
  {
    name: '執行機關資源回收量',
    agency: '環境部',
    url: 'https://data.gov.tw/dataset/89046',
    freq: '每月',
  },
  {
    name: '空氣品質指標（AQI）概況',
    agency: '環境部',
    url: 'https://data.gov.tw/dataset/89029',
    freq: '每月',
  },
  {
    name: '主要水庫優養指數',
    agency: '環境部',
    url: 'https://data.gov.tw/dataset/89037',
    freq: '每年',
  },
  {
    name: '國際原油價格',
    agency: '經濟部能源署',
    url: 'https://data.gov.tw/dataset/6029',
    freq: '每天',
  },
  {
    name: '國內能源消費月資料',
    agency: '經濟部能源署',
    url: 'https://data.gov.tw/dataset/161208',
    freq: '每月',
  },
  {
    name: '依賴人口比率（扶養比、老化指數）',
    agency: '內政部統計處',
    url: 'https://data.gov.tw/dataset/14229',
    freq: '每月',
  },
  {
    name: '流感與腸病毒併發重症、結核病每週確定病例',
    agency: '衛生福利部疾病管制署',
    url: 'https://data.cdc.gov.tw/',
    freq: '每週',
  },
  {
    name: '消費者物價基本分類指數',
    agency: '行政院主計總處',
    url: 'https://data.gov.tw/dataset/44211',
    freq: '每月',
  },
  {
    name: '汽車數及機車數（各縣市）',
    agency: '國家發展委員會',
    url: 'https://data.gov.tw/dataset/6500',
    freq: '每年',
  },
  {
    name: '各縣市營利事業家數、營業稅申報情形',
    agency: '財政部財政資訊中心',
    url: 'https://data.gov.tw/dataset/8694',
    freq: '每年',
  },
  {
    name: '公害陳情案件數',
    agency: '環境部',
    url: 'https://data.gov.tw/dataset/89048',
    freq: '每月',
  },
  {
    name: '地方環保局環保罰鍰次數',
    agency: '環境部',
    url: 'https://data.gov.tw/dataset/89017',
    freq: '每月',
  },
  {
    name: '地方環保局環保實收罰鍰',
    agency: '環境部',
    url: 'https://data.gov.tw/dataset/89016',
    freq: '每月',
  },
  {
    name: '回收藥品',
    agency: '衛生福利部食品藥物管理署',
    url: 'https://data.gov.tw/dataset/6947',
    freq: '不定期',
  },
  {
    name: '違規食品廣告',
    agency: '衛生福利部食品藥物管理署',
    url: 'https://data.gov.tw/dataset/6949',
    freq: '每週',
  },
  {
    name: '市售商品檢查',
    agency: '經濟部標準檢驗局',
    url: 'https://data.gov.tw/dataset/96320',
    freq: '每月',
  },
  {
    name: '違反勞動法令事業單位公布名單',
    agency: '勞動部',
    url: 'https://data.gov.tw/dataset/109896',
    freq: '每天',
  },
  {
    name: '各縣市再生能源別購入情形',
    agency: '台灣電力公司',
    url: 'https://data.gov.tw/dataset/29936',
    freq: '每年',
  },
  {
    name: '主要觀光遊憩據點遊客人次',
    agency: '交通部觀光署',
    url: 'https://data.gov.tw/dataset/8116',
    freq: '每年',
  },
  {
    name: '行動通信業務基地臺統計數',
    agency: '國家通訊傳播委員會',
    url: 'https://data.gov.tw/dataset/22592',
    freq: '每月',
  },
  {
    name: '登記工廠名錄',
    agency: '經濟部產業發展署',
    url: 'https://data.gov.tw/dataset/6569',
    freq: '每月',
  },
  {
    name: '工廠校正營運（按縣市別）',
    agency: '經濟部統計處',
    url: 'https://data.gov.tw/dataset/6847',
    freq: '每年',
  },
  {
    name: '全國立案短期補習班基本資料',
    agency: '教育部',
    url: 'https://data.gov.tw/dataset/16461',
    freq: '每週',
  },
  {
    name: '幼兒園名錄',
    agency: '教育部統計處',
    url: 'https://data.gov.tw/dataset/6086',
    freq: '每學年',
  },
  {
    name: '就業服務人數統計',
    agency: '勞動部勞動力發展署',
    url: 'https://data.gov.tw/dataset/61116',
    freq: '每月',
  },
  {
    name: '就業服務之求職及求才人數（按職業、辦理單位）',
    agency: '勞動部',
    url: 'https://data.gov.tw/dataset/146549',
    freq: '每年',
  },
  {
    name: '藝文活動',
    agency: '文化部',
    url: 'https://data.gov.tw/dataset/6478',
    freq: '每天',
  },
  {
    name: '消防緊急救護服務',
    agency: '內政部消防署',
    url: 'https://statis.moi.gov.tw/micst/webMain.aspx?k=defjsp',
    freq: '每月',
  },
  {
    name: '老人福利機構名冊',
    agency: '衛生福利部社會及家庭署',
    url: 'https://data.gov.tw/dataset/8572',
    freq: '每半年',
  },
  {
    name: '老人長期照顧、安養機構概況',
    agency: '衛生福利部社會及家庭署',
    url: 'https://data.gov.tw/dataset/161626',
    freq: '不定期',
  },
  {
    name: '取締酒後駕車與交通違規舉發件數',
    agency: '內政部警政署',
    url: 'https://ba.npa.gov.tw/statis/webMain.aspx?k=defjsp',
    freq: '每月',
  },
  {
    name: '產業及社福移工人數－按國籍及縣市分',
    agency: '勞動部勞動力發展署',
    url: 'https://data.gov.tw/dataset/41881',
    freq: '每年',
  },
  {
    name: '產業及社福移工人數－按產業分',
    agency: '勞動部勞動力發展署',
    url: 'https://data.gov.tw/dataset/41880',
    freq: '每年',
  },
  {
    name: '公共圖書館統計',
    agency: '國立公共資訊圖書館',
    url: 'https://data.gov.tw/dataset/6425',
    freq: '每年',
  },
  {
    name: '地下水位',
    agency: '經濟部水利署',
    url: 'https://data.gov.tw/dataset/161082',
    freq: '每日',
  },
  {
    name: '地下水觀測井井況',
    agency: '經濟部水利署',
    url: 'https://data.gov.tw/dataset/32718',
    freq: '每週',
  },
  {
    name: '地層下陷 GNSS 監測',
    agency: '經濟部水利署',
    url: 'https://data.gov.tw/dataset/36694',
    freq: '每年',
  },
  {
    name: '遷入遷出統計表',
    agency: '內政部戶政司',
    url: 'https://data.gov.tw/dataset/77144',
    freq: '每月',
  },
  {
    name: '中獎電子發票統計－依鄉鎮市區',
    agency: '財政部財政資訊中心',
    url: 'https://data.gov.tw/dataset/24840',
    freq: '每兩個月',
  },
  {
    name: '中獎電子發票統計－依行業別',
    agency: '財政部財政資訊中心',
    url: 'https://data.gov.tw/dataset/24839',
    freq: '每兩個月',
  },
  {
    name: '地方檢察署毒品案件偵查終結件數',
    agency: '法務部統計處',
    url: 'https://data.gov.tw/dataset/101326',
    freq: '每月',
  },
  {
    name: '農作物災害損失',
    agency: '農業部農糧署',
    url: 'https://data.gov.tw/dataset/113948',
    freq: '每年',
  },
  {
    name: '新住民子女就讀國中小學生數',
    agency: '教育部統計處',
    url: 'https://data.gov.tw/dataset/46320',
    freq: '每學年',
  },
  {
    name: '年度犬貓統計表',
    agency: '農業部',
    url: 'https://data.gov.tw/dataset/41771',
    freq: '約兩年',
  },
  {
    name: '自來水水質抽驗檢驗結果',
    agency: '環境部',
    url: 'https://data.gov.tw/dataset/89035',
    freq: '每月',
  },
  {
    name: '包裝及盛裝飲用水水源水質抽驗資料',
    agency: '環境部',
    url: 'https://data.gov.tw/dataset/28180',
    freq: '每月',
  },
  {
    name: '勞工保險投保人數－按地區別、投保薪資及性別',
    agency: '勞動部勞工保險局',
    url: 'https://data.gov.tw/dataset/119861',
    freq: '每年',
  },
  {
    name: '原住民族人口－按縣市與族別',
    agency: '原住民族委員會',
    url: 'https://data.gov.tw/dataset/145512',
    freq: '每月',
  },
  {
    name: 'A2 類道路交通事故',
    agency: '內政部警政署',
    url: 'https://data.gov.tw/dataset/13139',
    freq: '每半個月',
  },
  {
    name: '全國公廁建檔資料',
    agency: '環境部',
    url: 'https://data.moenv.gov.tw/dataset/detail/FAC_P_07',
    freq: '每月',
  },
  {
    name: '生活地圖的商店、餐飲、醫療、學校與公共設施，以 ODbL 授權',
    agency: 'OpenStreetMap 貢獻者',
    url: 'https://www.openstreetmap.org/copyright',
    freq: '每月',
  },
]

const MINISTRIES = [
  '交通部',
  '經濟部',
  '環境部',
  '衛生福利部',
  '內政部',
  '農業部',
  '教育部',
  '財政部',
  '行政院',
]
const STATE_OWNED = ['台灣電力公司', '台灣中油', '台灣自來水公司', '臺北自來水事業處']
const agencyOf = (a: string) => {
  const m = MINISTRIES.find((p) => a.startsWith(p))
  if (m) return m
  if (STATE_OWNED.some((p) => a.startsWith(p))) return '公營事業'
  return '其他機關'
}
const agencies = computed(() => {
  const count = new Map<string, number>()
  for (const s of sources) {
    const a = agencyOf(s.agency)
    count.set(a, (count.get(a) ?? 0) + 1)
  }
  const last = (n: string) => (n === '其他機關' ? 1 : 0)
  return [...count.entries()]
    .sort((a, b) => last(a[0]) - last(b[0]) || b[1] - a[1])
    .map(([name, n]) => ({ name, n }))
})
const query = ref('')
const agency = ref('')
const shown = computed(() => {
  const q = query.value.trim().toLowerCase()
  return sources.filter(
    (s) =>
      (!agency.value || agencyOf(s.agency) === agency.value) &&
      (!q || `${s.name} ${s.agency}`.toLowerCase().includes(q)),
  )
})
</script>

<template>
  <div v-if="!section" class="page about">
    <section class="hero">
      <div class="hero-text">
        <div class="page-title">
          <h1>臺灣儀表板</h1>
          <div class="tools hero-actions">
            <RouterLink to="/" class="hero-btn primary"
              ><span class="mi" aria-hidden="true">space_dashboard</span>前往儀表板</RouterLink
            >
            <RouterLink to="/developers" class="hero-btn"
              ><span class="mi" aria-hidden="true">code</span>開放資料 API</RouterLink
            >
            <a href="https://github.com/dashboard-tw" rel="noopener" class="hero-btn"
              ><BrandIcon name="github" class="gh" />GitHub</a
            >
          </div>
        </div>
        <p class="tagline">
          <span class="visually-hidden">{{ TAGLINE }}</span>
          <span aria-hidden="true"
            >{{ TAGLINE.slice(0, typed) }}<span v-if="typing" class="caret"></span
          ></span>
        </p>
      </div>
      <IntroVideo class="hero-video" place="about" />
    </section>

    <ul class="cards" :style="{ '--cols': CARDS.length }">
      <li v-for="c in CARDS" :key="c.to">
        <RouterLink :to="c.to">
          <strong>{{ c.title }}</strong>
          <span>{{ c.desc }}</span>
          <span class="go">前往<span class="mi" aria-hidden="true">east</span></span>
        </RouterLink>
      </li>
    </ul>
  </div>

  <div v-else class="page">
    <DocLayout>
      <div class="page-title">
        <h1>{{ TITLES[section] }}</h1>
      </div>

      <div v-if="section === 'site'" class="doc">
        <p class="doc-alert">
          本站是雲際科技工作室發起與維護的公益專案，不隸屬於任何政府機關。資料可能延遲或有誤，重要決定請以各機關公告為準。
        </p>
        <p>
          dashboard.tw
          把散落各處的政府開放資料，整理成一目了然的儀表板，並長期保存歷史資料。官方只提供即時數值的資料，本站也會保留下來。
        </p>
        <p>
          圖表可以下載與嵌入，資料也能透過
          <RouterLink to="/developers">開放資料 API</RouterLink> 免費取得。
        </p>
        <p>
          本站列於政府資料開放平臺「<a href="https://data.gov.tw/high_value_datasets" rel="noopener"
            >高應用價值主題專區</a
          >」的<a href="https://data.gov.tw/applications/136217" rel="noopener">主題應用案例</a>。
        </p>
        <h2>原始碼</h2>
        <p>
          原始碼以
          <a href="https://www.gnu.org/licenses/agpl-3.0.html" rel="noopener">AGPL-3.0</a>
          授權公開於 <a href="https://github.com/dashboard-tw" rel="noopener">GitHub</a>，架構參考<a
            href="https://github.com/tpe-doit/Taipei-City-Dashboard"
            rel="noopener"
            >臺北城市儀表板</a
          >。
        </p>
      </div>

      <div v-else-if="section === 'archive'" class="doc">
        <p>
          下面這些資料，官方只公布最新的數值。本站從開站起每天自動保存，可以看過去的變化，也能用開放資料
          API 下載。
        </p>
        <table class="doc-table archive">
          <thead>
            <tr>
              <th scope="col">資料</th>
              <th scope="col">官方公布</th>
              <th scope="col">本站開始保存</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="r in archive" :key="r.name">
              <td>{{ r.name }}</td>
              <td>{{ r.official }}</td>
              <td>{{ r.since }}</td>
            </tr>
          </tbody>
        </table>
      </div>

      <template v-else-if="section === 'sources'">
        <div class="doc">
          <p>
            政府開放資料依<a href="https://data.gov.tw/license" rel="noopener"
              >政府資料開放授權條款第 1 版</a
            >使用。地圖上的動態雲圖來自 NASA GIBS
            提供的向日葵衛星影像，縣市界線來自內政部國土測繪中心。每張圖表下方都有標示來源機關。
          </p>
          <p class="credit">
            <span>臺鐵、高鐵、YouBike、電動車充電站與航班資料介接「交通部TDX平臺」</span>
            <a href="https://tdx.transportdata.tw/" rel="noopener" class="credit-logo">
              <img
                src="/partners/tdx-logo.png"
                alt="交通部TDX運輸資料流通服務"
                width="184"
                height="34"
              />
            </a>
          </p>
        </div>
        <section class="card sources" aria-label="資料來源清單">
          <div class="tools">
            <input
              v-model="query"
              class="input"
              type="search"
              placeholder="搜尋資料或機關"
              aria-label="搜尋資料來源"
            />
            <select v-model="agency" class="select" aria-label="依機關篩選">
              <option value="">全部機關（{{ sources.length }}）</option>
              <option v-for="a in agencies" :key="a.name" :value="a.name">
                {{ a.name }}（{{ a.n }}）
              </option>
            </select>
          </div>
          <div class="table-wrap">
            <table class="doc-table">
              <thead>
                <tr>
                  <th>資料</th>
                  <th>提供機關</th>
                  <th>更新頻率</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="s in shown" :key="s.url + s.name">
                  <td>
                    <a :href="s.url" rel="noopener" target="_blank">{{ s.name }}</a>
                    <span class="meta">{{ s.agency }}・{{ s.freq }}</span>
                  </td>
                  <td>{{ s.agency }}</td>
                  <td class="freq">{{ s.freq }}</td>
                </tr>
                <tr v-if="!shown.length">
                  <td colspan="3" class="empty">找不到符合的資料來源</td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>
      </template>

      <div v-else-if="section === 'partners'" class="doc">
        <p>
          臺灣儀表板是一項社會公益專案，靠的是許多單位和個人一起完成。有人提供資料，有人協助主機和技術，也有人支持本站繼續運作。
        </p>
        <p>謝謝每一位合作夥伴的支持與幫助。</p>
        <p v-if="partnerError" role="alert">合作夥伴名單載入失敗，請稍後再試。</p>
        <template v-for="g in partners" :key="g.kind">
          <h2>{{ g.label }}</h2>
          <ul class="partners">
            <li v-for="p in g.items" :key="p.id">
              <component
                :is="p.url ? 'a' : 'div'"
                :href="p.url"
                :rel="p.url ? 'noopener' : undefined"
                class="partner"
                :class="{ 'no-logo': !p.logo_url }"
              >
                <img
                  v-if="p.logo_url"
                  :src="p.logo_url"
                  :alt="p.name"
                  :width="p.logo_round ? 56 : 40"
                  :height="p.logo_round ? 56 : 40"
                  class="partner-logo"
                  :class="{ round: p.logo_round }"
                />
                <strong>{{ p.name }}</strong>
                <span>{{ p.description }}</span>
              </component>
            </li>
          </ul>
        </template>
      </div>

      <div v-else-if="section === 'contact'" class="doc">
        <p>
          一般聯絡請寄
          <a href="mailto:support@dashboard.tw">support@dashboard.tw</a>。<template
            v-if="feedbackOpen"
            >資料有誤或有任何建議，也可以到<RouterLink to="/feedback/want">意見交流</RouterLink
            >提出。</template
          >
        </p>
        <p>
          想交流或即時討論，歡迎加入我們的
          <a href="https://discord.gg/gU5gndueZH" rel="noopener">Discord</a>。
        </p>
        <p>
          想在 LINE 查天氣和空氣品質，可以加入我們的
          <a href="https://line.dashboard.tw/">LINE 官方帳號</a>。
        </p>
      </div>
    </DocLayout>
  </div>
</template>

<style scoped>
.about {
  padding-top: 1rem;
  background: var(--surface);
  box-shadow: 0 0 0 100vmax var(--surface);
  clip-path: inset(0 -100vmax -100vmax);
}
.hero {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
  align-items: center;
  gap: 2.5rem 4rem;
  padding: 3.5rem 0 3rem;
  border-bottom: 1px dashed var(--border-strong);
}
.hero-text {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
}
.hero .page-title {
  display: contents;
}
.hero h1 {
  --g1: #6b6b6b;
  --g2: #2468cc;
  order: 1;
  margin: 0;
  padding-bottom: 0.1em;
  background: linear-gradient(75deg, var(--g1), var(--g2) 70%, var(--g1)) 0 50% / 200% 100%;
  -webkit-background-clip: text;
  background-clip: text;
  color: transparent;
  animation: hero-flow 4.5s ease-in-out both;
  font-size: clamp(2.6rem, 5vw, 4rem);
  font-weight: 700;
  letter-spacing: 0.06em;
}
:root[data-theme='dark'] .hero h1 {
  --g1: #a8a8a8;
  --g2: #5a9cf8;
}
@media (prefers-color-scheme: dark) {
  :root:not([data-theme='light']) .hero h1 {
    --g1: #a8a8a8;
    --g2: #5a9cf8;
  }
}
@keyframes hero-flow {
  from {
    background-position: 100% 50%;
  }
  to {
    background-position: 0 50%;
  }
}
.tagline {
  order: 2;
  min-height: 1.6em;
  margin: 0.75rem 0 1.75rem;
  color: var(--text-secondary);
  font-size: clamp(1.15rem, 2vw, 1.5rem);
  letter-spacing: 0.04em;
}
.caret {
  display: inline-block;
  width: 3px;
  height: 1.15em;
  margin-left: 3px;
  vertical-align: -0.2em;
  background: var(--accent);
  animation: caret-blink 1s step-end infinite;
}
@keyframes caret-blink {
  50% {
    opacity: 0;
  }
}
@media (prefers-reduced-motion: reduce) {
  .hero h1,
  .caret {
    animation: none;
  }
}
.hero-actions {
  order: 3;
  justify-content: center;
  margin: 0;
  font-size: 1rem;
}
.hero-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  padding: 0.45rem 1rem;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--bg);
  color: var(--text-primary);
  text-decoration: none;
}
.hero-btn:not(.primary) {
  border-color: transparent;
}
.hero-btn:hover {
  border-color: var(--accent);
}
.hero-btn.primary {
  border-color: var(--accent-strong);
  background: var(--accent-strong);
  color: #ffffff;
}
.hero-btn .mi {
  font-size: 1.15rem;
}
.hero-btn .gh {
  width: 1.1rem;
  height: 1.1rem;
}
.hero-video {
  margin: 0;
}
.hero-video :deep(.frame) {
  overflow: hidden;
  border-radius: var(--radius);
  background: var(--bg);
}
.cards {
  display: grid;
  grid-template-columns: repeat(var(--cols, 4), minmax(0, 1fr));
  gap: 1rem;
  margin: 3.5rem 0 4rem;
  padding: 0;
  list-style: none;
}
.cards a {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
  height: 100%;
  padding: 1.25rem 1.25rem 1rem;
  border: 1px solid transparent;
  border-radius: var(--radius);
  background: var(--bg);
  color: var(--text-secondary);
  text-decoration: none;
}
.cards a:hover {
  border-color: var(--accent);
}
.cards strong {
  color: var(--text-primary);
  font-size: 1.3rem;
}
.go {
  display: inline-flex;
  align-self: flex-end;
  align-items: center;
  gap: 0.25rem;
  margin-top: auto;
  padding: 0.3rem 0.7rem;
  border-radius: var(--radius);
  background: var(--accent-strong);
  color: #ffffff;
  font-size: 0.95rem;
}
.go .mi {
  font-size: 1rem;
}
.partners {
  display: grid;
  gap: 0.75rem;
  margin: 0 0 1.5rem;
  padding: 0;
  list-style: none;
}
.partner {
  display: grid;
  grid-template-columns: 3.5rem minmax(0, 1fr);
  grid-template-rows: auto auto;
  column-gap: 1rem;
  row-gap: 0.2rem;
  align-items: center;
  padding: 1rem 1.25rem;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  color: var(--text-secondary);
  text-decoration: none;
}
.partner.no-logo {
  grid-template-columns: minmax(0, 1fr);
}
a.partner:hover {
  border-color: var(--accent);
}
.partner strong {
  align-self: end;
  color: var(--text-primary);
}
.partner span {
  align-self: start;
}
.partner-logo {
  grid-row: 1 / span 2;
  width: 3.5rem;
  height: 3.5rem;
  object-fit: contain;
}
.partner-logo.round {
  border-radius: 50%;
  object-fit: cover;
}
@media (max-width: 62em) {
  .hero {
    grid-template-columns: minmax(0, 1fr);
    padding: 2rem 0 2.5rem;
  }
  .cards {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    margin-top: 2.5rem;
  }
}
@media (max-width: 30em) {
  .cards {
    grid-template-columns: minmax(0, 1fr);
  }
}
.credit {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.5rem 1rem;
}
.credit-logo {
  display: inline-flex;
  padding: 6px 10px;
  border-radius: var(--radius);
  background: #ffffff;
}
.credit-logo img {
  display: block;
  height: 34px;
  width: auto;
}
#sources {
  scroll-margin-top: calc(var(--header-h) + 1rem);
}
.sources {
  max-width: 62.5rem;
  margin: 0.25rem 0 0.5rem;
  padding: var(--font-m);
}
.tools {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 0.5rem;
}
.input {
  flex: 1 1 14rem;
  max-width: 20rem;
  padding: 4px 8px;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--bg);
  color: var(--text-primary);
  font: inherit;
  font-size: var(--font-ms);
}
.table-wrap {
  overflow-x: auto;
}
.doc-table td a {
  color: var(--text-primary);
  text-decoration: underline;
  text-underline-offset: 0.2em;
}
.doc-table td a:hover {
  color: var(--accent);
  text-decoration: underline;
}
.doc-table td {
  color: var(--text-secondary);
}
.freq {
  white-space: nowrap;
}
.meta {
  display: none;
}
@media (max-width: 37.5em) {
  .doc-table:not(.archive) th:not(:first-child),
  .doc-table:not(.archive) td:not(:first-child) {
    display: none;
  }
  .meta {
    display: block;
    color: var(--text-muted);
    font-size: 0.8rem;
  }
}
.empty {
  padding: 1.5rem 0.75rem;
  color: var(--text-muted);
  text-align: center;
}
.archive {
  margin: 0.5rem 0 1rem;
}
</style>
