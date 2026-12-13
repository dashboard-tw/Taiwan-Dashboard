# 臺灣儀表板 前端

網站的前端，用 Vue 3 與 TypeScript 寫成，以 Vite 建置。

圖表用 ApexCharts，地圖用 MapLibre GL。儀表板與圖表的內容都來自後端的元件設定，新增圖表通常不用改前端。

## 目錄

- [快速開始](#快速開始)
- [指令](#指令)
- [程式結構](#程式結構)
- [圖表](#圖表)
- [無障礙](#無障礙)
- [文字](#文字)

## 快速開始

需要 Node.js 22 以上，以及一個執行中的後端。後端的啟動方式見[專案的快速開始](../README.md#快速開始)。

```bash
npm ci
DASHBOARD_BE_URL=http://127.0.0.1:3000 npm run dev
```

打開 http://127.0.0.1:5173 。開發伺服器會把 `/api` 與 `/downloads` 轉給 `DASHBOARD_BE_URL` 指定的後端。

請用 `127.0.0.1` 開網站，不要用 `localhost`，登入時的來源檢查才會通過。

## 指令

| 指令 | 用途 |
|---|---|
| `npm run dev` | 開發伺服器，修改後自動更新 |
| `npm run build` | 建置正式版本到 `dist/` |
| `npm run preview` | 預覽建置後的網站 |
| `npm test` | 執行測試 |
| `npm run typecheck` | 型別檢查 |
| `npm run lint` | 程式碼檢查 |
| `npm run format` | 自動排版，`format:check` 只檢查不修改 |

`npm run build` 最後會執行 `prerender.mjs`，把隱私權政策與使用條款預先產生成 HTML，讓沒有執行 JavaScript 的瀏覽器也能閱讀。

## 程式結構

```
src/
  main.ts           進入點
  App.vue           網站外框
  router/           網址與頁面
  views/            頁面，包含後台 admin/ 與帳號 me/
  components/
    charts/         各種圖表
    map/            地圖模式
    layout/         頂部列、側邊欄、警報跑馬燈
    dialogs/        組件資訊、下載、內嵌等對話框
    developers/     開放資料 API 文件
    skeleton/       載入中的畫面
  composables/      共用的狀態與邏輯
  stores/           Pinia 狀態
  api/              呼叫後端的函式與型別
  lib/              格式化、分級配色、地圖等工具
  i18n/             介面文字
  style.css         色彩、字級等樣式變數
public/             圖示、分享圖片等靜態檔案
```

## 圖表

元件設定的 `chart_types` 決定可以切換哪些圖表：

| 類型 | 圖表 |
|---|---|
| `CountyMapChart` | 縣市地圖 |
| `BarChart` | 橫向長條圖 |
| `ColumnChart` | 直條圖 |
| `TimelineSeparateChart` | 折線圖 |
| `TimelineStackedChart` | 堆疊面積圖 |
| `DonutChart` | 圓餅圖 |
| `TreemapChart` | 矩形樹狀圖 |
| `NumberChart` | 數字卡 |
| `ListChart` | 列表 |
| `ImageChart` | 雷達、衛星雲圖等圖片輪播 |
| `CandidateChart`、`LiveBoardChart` | 選舉的候選人與即時開票 |
| `SatelliteCountChart`、`SatelliteSkyChart`、`SatellitePassChart` | 臺灣上空的衛星數量、位置和經過時間 |

縣市地圖的配色分級寫在 `src/lib/levels.ts`。沒有設定分級的元件，會依資料自動分成四級。

每種圖表有自己的動畫，請不要統一改成淡入：

- 縣市地圖：一個縣市一個縣市填色
- 折線圖：第一次由左往右畫，之後有新資料時往左滑
- 數字卡：第一次從 0 數上去，之後從舊值數到新值
- 長條圖與圓餅圖：用 ApexCharts 內建的長出動畫

載入中的畫面要和載入後一樣大，版面不能跳動。修改 `ChartView.vue` 後，請跑 `npm test` 並在瀏覽器把各儀表板看過一遍。

## 無障礙

網站依無障礙網頁規範 AA 等級設計，修改時請維持：

- 每頁只有一個 `h1`，標題層級不跳號
- 頁面標題的結構是 `div.page-title > h1 + .tools`
- 字級與斷點用 `rem` 或 `em`，文字欄寬在 `40em` 以內
- 手機版側邊欄按 Esc 或焦點離開時會關閉
- 會自動更新的文字設定 `aria-live="off"`
- 另開新視窗的連結由 `src/lib/newWindow.ts` 加上說明，請不要移除
- 頁面開頭的跳過連結依序是「跳到主要內容」「網站導覽」
- 滑桿要有真正的 `<label>`

## 文字

介面文字用繁體中文，放在 `src/i18n/zh-TW.ts` 與各元件裡。

- 一句話只講一件事，寫短句
- 用常見的介面用語，例如「綁定成功」「已登出」「確定要刪除嗎？」
- 網站上用「臺」，機關和公司名稱照原名
