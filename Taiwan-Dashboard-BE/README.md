# 臺灣儀表板 後端

網站與開放資料 API 的後端，用 Go 寫成。

整個後端是一個程式 `dashboardtw`。`serve` 提供網站、API 與 MCP 伺服器，`worker` 定期抓取各機關的開放資料，兩者共用一個 PostgreSQL 資料庫。

## 目錄

- [快速開始](#快速開始)
- [指令](#指令)
- [環境變數](#環境變數)
- [程式結構](#程式結構)
- [資料庫](#資料庫)
- [元件設定](#元件設定)
- [資料管線](#資料管線)
- [測試](#測試)

## 快速開始

需要 Go 與 PostgreSQL 16 加 PostGIS。用 Docker 準備資料庫最簡單，步驟見[專案的快速開始](../README.md#快速開始)。

```bash
go run ./cmd/dashboardtw migrate up
go run ./cmd/dashboardtw admin import
go run ./cmd/dashboardtw serve
```

另開一個終端機啟動 worker，開始抓資料：

```bash
go run ./cmd/dashboardtw worker
```

只想跑一次某個資料集：

```bash
go run ./cmd/dashboardtw worker run aqi_obs
```

## 指令

| 指令 | 用途 |
|---|---|
| `serve` | 啟動網站、API 與 MCP 伺服器 |
| `worker` | 依排程執行所有資料管線 |
| `worker run <資料集>` | 執行指定的資料管線一次，`--all` 執行全部 |
| `worker list` | 列出所有資料管線與排程 |
| `migrate up` | 建立或更新資料表 |
| `migrate status` | 列出已經套用的 migration |
| `migrate down` | 還原最近一個 migration |
| `admin import [檔案]` | 匯入儀表板與元件設定，沒有指定檔案時用內建的 `seed/mvp.json` |
| `admin create --name <名稱>` | 建立管理員，給開發用登入使用 |
| `admin processing <資料集>` | 暫停抓取指定的資料集，`--off` 恢復 |
| `admin dev-account <Email>` | 把帳號設為開發者帳號，不受 API 額度限制 |
| `export` | 產生每月大量下載的檔案 |
| `report` | 印出某段期間的網站與 API 使用統計 |

每個指令都可以加 `--help` 看詳細說明。

## 環境變數

除了 `DATABASE_URL`，其他都是選填，沒有設定時用開發用的預設值。正式環境至少要設定 `APP_ENV=production`、`DATABASE_URL`、`READER_DATABASE_URL` 與 `PUBLIC_ORIGINS`。

### 基本

| 變數 | 說明 |
|---|---|
| `APP_ENV` | `development` 或 `production` |
| `HTTP_ADDR` | 監聽的位址，例如 `127.0.0.1:3000` |
| `DATABASE_URL` | 資料庫連線 |
| `READER_DATABASE_URL` | 元件查詢用的唯讀連線，正式環境必填 |
| `PUBLIC_ORIGINS` | 網站的網址，可以用逗號分隔多個。登入與帳號相關的請求只接受這些來源 |
| `WEB_DIR` | 前端 build 後的資料夾，設定後由後端直接提供網站 |
| `IMAGE_DIR` | 雷達、衛星雲圖等圖檔的資料夾 |
| `DOWNLOAD_DIR` | 每月大量下載檔案的資料夾 |
| `CLIENT_IP_HEADER` | 放在反向代理後面時，存放訪客 IP 的標頭 |
| `SITE_INDEXABLE` | `true` 時允許搜尋引擎收錄 |
| `SERVE_ROLE` | `site`、`api`、`mcp` 或 `notify`。只回應這部分的路徑，沒設定時全部都回應。寄信和通知只在 `notify` 或沒設定時執行 |

### 登入

| 變數 | 說明 |
|---|---|
| `AUTH_DEV_LOGIN` | `true` 時開啟開發用登入，正式環境不能開 |
| `GITHUB_CLIENT_ID`、`GITHUB_CLIENT_SECRET` | GitHub 登入 |
| `GOOGLE_CLIENT_ID`、`GOOGLE_CLIENT_SECRET` | Google 登入 |
| `APPLE_CLIENT_ID`、`APPLE_TEAM_ID`、`APPLE_KEY_ID`、`APPLE_PRIVATE_KEY` | Apple 登入 |
| `APPLE_APP_ID` | iOS App 的 Universal Links，格式是 Team ID 加 Bundle ID |
| `APPLE_APP_STORE_ID` | Safari 的 App 橫幅，App 上架後再填 |
| `ANDROID_APP_PACKAGE`、`ANDROID_CERT_SHA256` | 安卓 App Links，憑證指紋多個用逗號分隔 |
| `APP_ATTEST_APP_ID` | iOS App 用 App Attest 換通行證，格式是 Team ID 加 Bundle ID |
| `APP_ATTEST_ALLOW_DEV` | 接受開發版 App 的驗證，上架後改回 `false` |
| `APP_DEV_SECRET` | 模擬器開發用的密鑰，至少 32 字元，正式站不要填 |
| `APNS_KEY_ID`、`APNS_TEAM_ID`、`APNS_KEY` | iOS 推播，`APNS_KEY` 填 .p8 金鑰的內容或它的 base64 |
| `APNS_TOPIC` | iOS 推播的 Bundle ID，預設 `tw.dashboard.app` |
| `FCM_CREDENTIALS` | 安卓推播，填 Firebase 服務帳號的 JSON 或它的 base64 |
| `EMAIL_KEY` | 加密保存 Email 的金鑰，正式環境開啟登入時必填 |
| `TURNSTILE_SITE_KEY`、`TURNSTILE_SECRET` | Cloudflare Turnstile 機器人驗證 |

GitHub 與 Google 登入的設定方式見 [docs/oauth-setup.md](../docs/oauth-setup.md)。

### 資料來源

| 變數 | 說明 |
|---|---|
| `MOENV_API_KEY` | 環境部開放資料 |
| `CWA_API_KEY` | 中央氣象署開放資料 |
| `TDX_CLIENT_ID`、`TDX_CLIENT_SECRET` | 交通部 TDX，可以再設 `_2`、`_3` 結尾的第二、三組帳號分攤額度 |

沒有設定金鑰的資料來源，worker 會略過。

### 寄信

| 變數 | 說明 |
|---|---|
| `MAIL_MODE` | `smtp` 或 `brevo`，沒有設定時不寄信 |
| `MAIL_FROM`、`MAIL_FROM_NAME` | 寄件人 |
| `SMTP_HOST`、`SMTP_PORT`、`SMTP_USER`、`SMTP_PASSWORD` | SMTP 設定 |
| `BREVO_API_KEY`、`BREVO_WEBHOOK_TOKEN` | Brevo 設定 |
| `MAIL_DAILY_LIMIT` | 每天最多寄幾封，`0` 代表不限 |
| `MAIL_SANDBOX` | `true` 時 Brevo 只檢查請求，不會寄出 |

### 其他

| 變數 | 說明 |
|---|---|
| `GA_PROPERTY_ID`、`GA_KEY_FILE` | 用 Google Analytics 的瀏覽次數更新網站的瀏覽人次 |
| `IMAGE_PROXY_URL` | 本機沒有圖檔時，改從這個網址取得 |
| `DATABASE_SHARED` | 連到別人共用的資料庫時設為 `true`，會拒絕執行修改資料的指令 |

## 程式結構

```
cmd/dashboardtw/    程式進入點
internal/
  cli/              各個指令與資料管線的排程
  config/           讀取環境變數
  api/              網站與開放資料 API 的路由
  auth/             登入、API 憑證與 OAuth 授權伺服器
  component/        元件設定的匯入、SQL 檢查與執行
  screen/           網站畫面用的資料
  opendata/         開放資料 API 的資料集與 OpenAPI 文件
  mcpserver/        MCP 伺服器
  pipeline/         資料管線的共用工具、排程與重試
  sources/          各資料來源的資料管線
  notify/、mail/    通知信與寄信
  hooks/            Discord、Slack、Telegram 的管理通知
  db/               資料庫連線與唯讀權限
  testdb/           測試用的暫時資料庫
migrations/         資料表
seed/               儀表板與元件設定
```

## 資料庫

資料表用 [goose](https://github.com/pressly/goose) 管理，放在 `migrations/`。新增或修改資料表時，新增一個 migration，不要改已經有的。

資料分成三個 schema：

| schema | 內容 |
|---|---|
| `ref` | 縣市、測站、設施等參考資料 |
| `data` | 各資料集的觀測值與統計 |
| `app` | 帳號、API 憑證、元件設定、資料管線紀錄 |

元件的查詢用唯讀的 `dashboard_reader` 角色執行，只能讀 `ref` 與 `data`。

## 元件設定

網站上每張圖表都是一個元件，設定在 `seed/mvp.json`。新增圖表通常只要改這個檔案，不用改前端。

每個元件為全國與單一縣市各寫一段 SQL：

```json
{
  "slug": "permit-by-county",
  "name": "各縣市建造執照",
  "chart_types": ["CountyMapChart", "BarChart"],
  "unit": "件",
  "queries": [
    {
      "scope": "national",
      "data_shape": "by_county",
      "chart_sql": "SELECT s.area AS county_code, sum(s.cases) AS data FROM data.building_permit s ..."
    },
    {
      "scope": "county",
      "data_shape": "two_d",
      "chart_sql": "SELECT to_char(s.month, 'YYYY/MM') AS x_axis, s.cases AS data FROM data.building_permit s WHERE s.area = :county ..."
    }
  ]
}
```

查詢結果要符合 `data_shape` 的欄位：

| data_shape | 欄位 | 用途 |
|---|---|---|
| `by_county` | `county_code`、`data` | 縣市地圖、各縣市排行 |
| `two_d` | `x_axis`、`data` | 長條圖、數字 |
| `three_d`、`percent` | `x_axis`、`y_axis`、`data` | 分組或堆疊 |
| `time` | `x_axis` 為時間、`y_axis`、`data` | 折線圖 |

SQL 裡可以用 `:county`、`:from`、`:to`、`:step`、`:typhoon` 這幾個參數。改完用 `admin import` 匯入，匯入時會實際執行每段 SQL 檢查結果。

## 資料管線

每個資料來源放在 `internal/sources/` 的子資料夾，排程寫在 `internal/cli/worker.go`。所有資料來源與頻率見 [internal/sources/README.md](internal/sources/README.md)。

每次執行的結果都會記在資料庫。資料太久沒有更新時，網站上對應的元件會顯示提示。一天一次以下的管線失敗後會自動重試。

## 測試

```bash
gofmt -l .
go vet ./...
go test ./...
```

需要資料庫的測試，要設定 `TEST_DATABASE_URL` 指到有 PostGIS 的 PostgreSQL，帳號要能建立資料庫。沒有設定時會略過。測試會自己建立暫時的資料庫，跑完就刪除。

資料管線的測試用 `testdata/` 裡的範例檔，不會連到外部網站。
