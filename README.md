<p align="center">
  <a href="https://dashboard.tw"><img src="docs/brand/banner.jpg" alt="臺灣儀表板 Taiwan Dashboard" width="100%"></a>
</p>

<p align="center">用政府開放資料，看全臺各縣市的即時狀況。</p>

<p align="center">
  <a href="https://github.com/dashboard-tw/Taiwan-Dashboard/actions/workflows/ci.yml"><img src="https://github.com/dashboard-tw/Taiwan-Dashboard/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/dashboard-tw/Taiwan-Dashboard/actions/workflows/github-code-scanning/codeql"><img src="https://github.com/dashboard-tw/Taiwan-Dashboard/actions/workflows/github-code-scanning/codeql/badge.svg" alt="CodeQL"></a>
  <a href="https://www.codefactor.io/repository/github/dashboard-tw/taiwan-dashboard"><img src="https://www.codefactor.io/repository/github/dashboard-tw/taiwan-dashboard/badge" alt="CodeFactor"></a>
  <a href="https://www.bestpractices.dev/projects/17354"><img src="https://www.bestpractices.dev/projects/17354/badge" alt="OpenSSF Best Practices"></a>
  <a href="https://developer.mozilla.org/en-US/observatory/analyze?host=dashboard.tw"><img src="https://img.shields.io/mozilla-observatory/grade/dashboard.tw?publish&label=Mozilla%20Observatory" alt="Mozilla Observatory"></a>
  <br>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/dashboard-tw/Taiwan-Dashboard" alt="License: AGPL-3.0"></a>
  <a href="https://dashboard.tw"><img src="https://img.shields.io/website?url=https%3A%2F%2Fdashboard.tw&label=dashboard.tw" alt="Website"></a>
  <a href="https://github.com/dashboard-tw/Taiwan-Dashboard/commits/main"><img src="https://img.shields.io/github/last-commit/dashboard-tw/Taiwan-Dashboard" alt="Last commit"></a>
  <a href="https://discord.gg/gU5gndueZH"><img src="https://img.shields.io/badge/Discord-%E5%8A%A0%E5%85%A5%E8%A8%8E%E8%AB%96-5865f2?logo=discord&logoColor=white" alt="Discord"></a>
  <br>
  <a href="Taiwan-Dashboard-BE/go.mod"><img src="https://img.shields.io/github/go-mod/go-version/dashboard-tw/Taiwan-Dashboard?filename=Taiwan-Dashboard-BE%2Fgo.mod&logo=go&logoColor=white" alt="Go"></a>
  <a href="Taiwan-Dashboard-FE/package.json"><img src="https://img.shields.io/badge/Vue-3-42b883?logo=vuedotjs&logoColor=white" alt="Vue 3"></a>
  <a href="docker"><img src="https://img.shields.io/badge/PostgreSQL-PostGIS-4169e1?logo=postgresql&logoColor=white" alt="PostgreSQL + PostGIS"></a>
  <a href="https://www.npmjs.com/package/@dashboard-tw/sdk"><img src="https://img.shields.io/npm/v/@dashboard-tw/sdk?label=%40dashboard-tw%2Fsdk&logo=npm" alt="npm"></a>
  <br>
  <a href="https://accessibility.moda.gov.tw/Applications/Detail?category=20261122185312" title="無障礙網站"><img src="Taiwan-Dashboard-FE/public/badges/accessibility-aa.png" width="88" height="31" alt="通過AA無障礙網頁檢測"></a>
</p>

<p align="center">
  <a href="https://dashboard.tw">網站</a> ·
  <a href="https://www.youtube.com/watch?v=RBH7fTgMCIU">介紹影片</a> ·
  <a href="https://dashboard.tw/developers">開放資料 API</a> ·
  <a href="https://dashboard.tw/developers/mcp">MCP</a> ·
  <a href="https://dashboard.tw/showcase/app">應用活化</a> ·
  <a href="https://transparency.dashboard.tw">透明度報告</a> ·
  <a href="https://discord.gg/gU5gndueZH">Discord</a>
</p>

<p align="center">
  <a href="https://www.youtube.com/watch?v=RBH7fTgMCIU">
    <img src="https://img.youtube.com/vi/RBH7fTgMCIU/maxresdefault.jpg" alt="臺灣儀表板介紹影片" width="720">
  </a>
  <br>
  <sub>點圖片到 YouTube 觀看介紹影片</sub>
</p>

## 目錄

- [簡介](#簡介)
- [畫面](#畫面)
- [功能](#功能)
- [開放資料 API](#開放資料-api)
- [相關專案](#相關專案)
- [架構](#架構)
- [快速開始](#快速開始)
- [專案結構](#專案結構)
- [參與開發](#參與開發)
- [致謝](#致謝)
- [授權](#授權)
- [English](#english)

## 簡介

臺灣儀表板是雲際科技工作室的公益專案，不隸屬於任何政府機關。

網站把各機關的開放資料整理成圖表與地圖。主題包含天氣、防災、環境、能源、交通、醫療、經濟、人口與選舉，也保留歷史資料。

整理好的資料透過開放資料 API 免費提供給開發者。網站的程式碼全部公開在這個倉庫。

## 畫面

<table>
  <tr>
    <td width="50%"><img src="docs/brand/screenshots/home.jpg" alt="首頁總覽"><br><sub>首頁總覽</sub></td>
    <td width="50%"><img src="docs/brand/screenshots/map.jpg" alt="地圖模式"><br><sub>地圖模式</sub></td>
  </tr>
  <tr>
    <td><img src="docs/brand/screenshots/county.jpg" alt="臺北市總覽"><br><sub>縣市總覽</sub></td>
    <td><img src="docs/brand/screenshots/power.jpg" alt="電力"><br><sub>電力</sub></td>
  </tr>
  <tr>
    <td><img src="docs/brand/screenshots/weather.jpg" alt="天氣"><br><sub>天氣</sub></td>
    <td><img src="docs/brand/screenshots/developers.jpg" alt="開放資料 API 文件"><br><sub>開放資料 API 文件</sub></td>
  </tr>
</table>

## 功能

- 儀表板：四十多個主題、兩百多個元件，可以切換全臺或各縣市
- 地圖模式：雷達回波、衛星雲圖、風場、測站與設施疊在同一張地圖
- 歷史資料：多數元件可以查過去的數值
- 重大警報：強震、海嘯、颱風與豪雨警報會顯示在網站頂端
- 選舉專區：開票結果與歷屆選舉，可以看到鄉鎮市區
- 開放資料 API：一百多個資料集，有最新資料、歷史資料和每月大量下載，附 OpenAPI 文件
- 圖表嵌入：每個元件都能用 iframe 嵌入其他網站
- MCP 伺服器：Claude、ChatGPT、Cursor 等 AI 工具可以直接查詢資料與 API 文件，支援 OAuth 授權
- 通知：註冊、新裝置登入、API 用量等通知信，以及 Discord、Slack、Telegram 的管理通知
- 無障礙：依無障礙網頁規範 AA 等級設計，支援鍵盤操作與螢幕閱讀器

## 開放資料 API

登入網站後，到[我的 API 憑證](https://dashboard.tw/me/api-key)免費建立 Client Id 與 Client Secret。

```bash
# 換取 Access Token
curl -X POST "https://dashboard.tw/api/v1/auth/token" \
  -d grant_type=client_credentials \
  -d client_id="$DASHBOARD_TW_CLIENT_ID" \
  -d client_secret="$DASHBOARD_TW_CLIENT_SECRET"

# 查詢臺北市各測站的空氣品質
curl "https://dashboard.tw/api/v1/datasets/aqi_obs/latest?county=63000" \
  -H "Authorization: Bearer $DASHBOARD_TW_TOKEN"
```

### JavaScript 官方套件

[開源專案庫](https://github.com/dashboard-tw/js-sdk)

```bash
npm install @dashboard-tw/sdk
```

```ts
import { createClient } from '@dashboard-tw/sdk'

const tw = createClient()
const { data } = await tw.latest('aqi_obs', { county: '63000' })
```

### Python 官方套件

[開源專案庫](https://github.com/dashboard-tw/tw-dashboard/)

```bash
pip install tw-dashboard
```

```py
import asyncio
import os

from tw_dashboard import Client, County


async def main() -> None:
    async with Client(client_id=os.environ["CLIENT_ID"], client_secret=os.environ["CLIENT_SECRET"]) as client:
        data = await client.latest_aed(county=County.TAIPEI_CITY)


asyncio.run(main())
```

完整的端點、資料集與錯誤碼請看 [API 文件](https://dashboard.tw/developers)。

## 相關專案

| 專案 | 說明 |
|---|---|
| [js-sdk](https://github.com/dashboard-tw/js-sdk) | 官方 JavaScript 套件，取得資料，也能在 Vue、React 與網頁嵌入圖表 |
| [tw-dashboard](https://github.com/dashboard-tw/tw-dashboard) | Python 官方非同步套件，由貢獻者持續維護 |
| [SampleCode](https://github.com/dashboard-tw/SampleCode) | 十多種程式語言呼叫開放資料 API 的範例 |
| [DiscordBot](https://github.com/dashboard-tw/DiscordBot) | 用 Rust 寫的 Discord 機器人範例 |
| [WaterMonitor](https://github.com/dashboard-tw/WaterMonitor) | 全臺水庫水情儀表板範例 |

用本站資料做了作品嗎？歡迎到[應用活化](https://dashboard.tw/showcase/app)登錄。

## 架構

```mermaid
flowchart LR
  gov[各機關開放資料] --> worker[資料管線 worker]
  worker --> db[(PostgreSQL + PostGIS)]
  db --> api[API 伺服器 serve]
  api --> web[網站 Vue 3]
  api --> open[開放資料 API]
  api --> mcp[MCP 伺服器]
```

後端是同一個 Go 程式，`serve` 提供網站與 API，`worker` 定期抓取資料。圖表的查詢寫在元件設定裡，新增圖表不用改前端。

`serve` 可以用 `SERVE_ROLE` 分成網站、開放資料 API、MCP、寄信四個服務執行。其中一個忙碌或重新啟動時，其他的不受影響。

| 部分 | 使用 |
|---|---|
| 後端 | Go、Gin、pgx、goose |
| 資料庫 | PostgreSQL 16、PostGIS |
| 前端 | Vue 3、TypeScript、Vite、ApexCharts、MapLibre GL |
| 部署 | Docker、Docker Compose |

## 快速開始

### 用 Docker 啟動

需要 Docker。

```bash
git clone https://github.com/dashboard-tw/Taiwan-Dashboard.git
cd Taiwan-Dashboard/docker
docker compose up --build
```

啟動後打開 http://localhost:3000 。第一次啟動會建立資料表、匯入元件和[範例資料](db-sample-data/)。

要登入後台，先建立管理員，再用網站上的開發用登入：

```bash
docker compose exec app dashboardtw admin create --name 管理員
```

這組設定只給本機開發用。任何人都能用管理員身分登入，不要拿來對外部署。

要自動抓資料，把 `docker/.env.example` 複製成 `docker/.env`，填入各資料來源的金鑰，再啟動 worker：

```bash
docker compose --profile worker up --build
```

### 分開啟動前後端

開發時可以只用 Docker 跑資料庫，前後端在本機啟動，修改後馬上看到結果。需要 Go、Node.js 與 Docker。

```bash
# 資料庫
cd docker
docker compose up -d db
```

```bash
# 後端
cd Taiwan-Dashboard-BE
mkdir -p ../data/images ../data/downloads
export DATABASE_URL="postgres://postgres:devpassword@localhost:5433/taiwan_dashboard?sslmode=disable"
export HTTP_ADDR=127.0.0.1:3000
export PUBLIC_ORIGINS=http://127.0.0.1:5173
export AUTH_DEV_LOGIN=true
export IMAGE_DIR="$PWD/../data/images"
export DOWNLOAD_DIR="$PWD/../data/downloads"
go run ./cmd/dashboardtw migrate up
go run ./cmd/dashboardtw admin import
go run ./cmd/dashboardtw admin create --name 管理員
go run ./cmd/dashboardtw serve
```

```bash
# 前端，打開 http://127.0.0.1:5173
cd Taiwan-Dashboard-FE
npm ci
DASHBOARD_BE_URL=http://127.0.0.1:3000 npm run dev
```

更多設定：

- 登入設定：[docs/oauth-setup.md](docs/oauth-setup.md)
- 資料來源：[Taiwan-Dashboard-BE/internal/sources/README.md](Taiwan-Dashboard-BE/internal/sources/README.md)

## 專案結構

```
Taiwan-Dashboard-BE/
  cmd/dashboardtw/      程式進入點，serve、worker、migrate 等指令
  internal/api/         網站與開放資料 API
  internal/sources/     各資料來源的資料管線
  internal/mcpserver/   MCP 伺服器
  migrations/           資料表
  seed/                 儀表板與元件設定
Taiwan-Dashboard-FE/
  src/views/            頁面
  src/components/       圖表、地圖與介面元件
db-sample-data/         範例資料
docker/                 本機啟動
docs/                   設定說明與品牌素材
```

前後端各有更詳細的說明：

- [後端](Taiwan-Dashboard-BE/README.md)：指令、環境變數、資料庫、元件設定與資料管線
- [前端](Taiwan-Dashboard-FE/README.md)：開發方式、程式結構、圖表與無障礙

## 參與開發

歡迎回報問題、提出建議或送出 Pull Request。

- [參與開發](CONTRIBUTING.md)：開發流程與送出前要跑的檢查
- [行為準則](CODE_OF_CONDUCT.md)：參與討論時要遵守的規則
- [資安政策](SECURITY.md)：資安問題請私下回報，不要開公開的 issue
- [Discord](https://discord.gg/gU5gndueZH)：討論與提問

<a href="https://github.com/dashboard-tw/Taiwan-Dashboard/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=dashboard-tw/Taiwan-Dashboard" alt="貢獻者">
</a>

## 致謝

- 本專案參考了[臺北城市儀表板](https://github.com/taipei-doit/Taipei-City-Dashboard)的架構與設計，詳見 [NOTICE](NOTICE)
- 資料來自各機關的政府開放資料，每個圖表都有標示來源
- 交通資料來自交通部 TDX 運輸資料流通服務
- 生活地圖的商店、餐飲、醫療、學校與公共設施來自 [OpenStreetMap](https://www.openstreetmap.org/copyright) 貢獻者，以 ODbL 授權

## 授權

程式碼採用 [AGPL-3.0](LICENSE) 授權。修改後對外提供服務，也要公開修改後的原始碼。

圖表使用 ApexCharts 與 vue3-apexcharts。這兩個套件不是開源授權，也沒有包含在本倉庫中。自行架設前，請先確認你的組織符合 [ApexCharts 授權](https://apexcharts.com/license)的條件。詳見 [NOTICE](NOTICE)。

網站上的資料依各機關的授權條款使用，多數為[政府資料開放授權條款－第 1 版](https://data.gov.tw/license)。

## English

Taiwan Dashboard (dashboard.tw) is a free public-benefit project by CloudXact Studio. It is not affiliated with any government agency.

The site turns Taiwan government open data into charts and maps, including weather, disasters, air quality, energy, transport, health, the economy, population and elections. It keeps historical data and offers a free open data API.

- Website: https://dashboard.tw
- Open data API docs: https://dashboard.tw/developers
- Run it locally: see [快速開始](#快速開始).
- Contributing: issues and pull requests are welcome in English or Chinese. See [CONTRIBUTING.md](CONTRIBUTING.md).
- Security: please report vulnerabilities privately as described in [SECURITY.md](SECURITY.md).
- License: [AGPL-3.0](LICENSE).
- Charts use ApexCharts and vue3-apexcharts, which are not open source and are not included in this repository. If you host your own copy, get your own [ApexCharts license](https://apexcharts.com/license) first. See [NOTICE](NOTICE).

---

<p align="center">
  <sub>雲際科技工作室 · <a href="mailto:support@dashboard.tw">support@dashboard.tw</a></sub>
</p>
