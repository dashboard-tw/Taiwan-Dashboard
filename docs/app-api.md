# App 專用 API

這些 API 只給臺灣儀表板的 iOS 和安卓 App 用，路徑都在 `/api/v1` 底下。
每個請求都要帶 `X-App-Token` 標頭。通行證用 App Attest 或 Play Integrity 換，見 `/app/challenge`、`/app/attest`、`/app/token`。
沒帶或通行證無效時回應 401，錯誤碼是 `app_token_invalid`。

回應格式和網站其他 API 一樣。成功是 `{ "data": ..., "meta": {} }`，失敗是 `{ "error": { "code", "message" } }`。

## 通知清單

`GET /notifications/catalog`

回傳可以訂閱的通知。App 的設定頁照這份清單產生開關。

| 欄位 | 說明 |
|---|---|
| `key` | 通知代碼，訂閱時用 |
| `name`、`description` | 顯示在設定頁的名稱和說明 |
| `component` | 對應的元件代碼，點通知時用它開啟主題 |
| `scope` | `county` 只送給選了該縣市的裝置，`national` 全部都送 |
| `custom_threshold` | 是否可以自訂門檻 |
| `direction` | `up` 是數值往上跨過門檻時通知，`down` 是往下 |
| `threshold` | 預設門檻 |
| `threshold_min`、`threshold_max` | 可以自訂的範圍 |
| `unit` | 數值的單位 |

## 註冊裝置

`PUT /devices/{id}`

`id` 由 App 產生，用 UUID。重複呼叫會更新資料。
登入後呼叫時帶 Bearer token，裝置會連結到帳號。token 失效時回應 401，錯誤碼是 `app_session_invalid`。

```json
{
  "platform": "ios",
  "token": "推播 token",
  "sandbox": false,
  "app_version": "1.0 (3)",
  "locale": "zh-Hant-TW",
  "county": "63000",
  "sound": "dtw-afternoon.wav"
}
```

- `platform` 是 `ios` 或 `android`。
- `sandbox` 只有 iOS 用。Xcode 直接安裝的開發版填 `true`，TestFlight 和 App Store 版填 `false`。
- `county` 是內政部的五位數縣市代碼，可以不填。
- `sound` 是通知聲音的檔名，格式是 `dtw-名稱.wav`，名稱只能用小寫英文、數字和 `-`。也可以填 `default`。其他值或沒填都會存成 `default`，不會回錯誤。推播時 `aps.sound` 會用這個值。
- 同一個推播 token 換到新的裝置代碼時，舊的裝置會被刪除。

## 設定訂閱

`PUT /devices/{id}/subscriptions`

整批覆蓋這台裝置的訂閱。傳空陣列等於全部取消。

```json
{ "subscriptions": [{ "key": "aqi-high", "threshold": 150 }, { "key": "weather-warning" }] }
```

- 裝置還沒註冊時回應 404，錯誤碼是 `device_not_found`。
- 通知不存在、重複，或門檻超出範圍時回應 400。
- 不能自訂門檻的通知，不要帶 `threshold`。

## 刪除裝置

`DELETE /devices/{id}`

刪除裝置和它的全部訂閱，回應 204。使用者關掉通知時呼叫。

## 診斷資料

`POST /diagnostics`

只有使用者在 App 裡打開「分享診斷資料」時才送。

```json
{
  "kind": "diagnostic",
  "app_version": "1.0 (3)",
  "os_version": "iOS 27.1",
  "device_model": "iPhone18,1",
  "payload": { "MXDiagnosticPayload 或 MXMetricPayload 的 JSON": "..." }
}
```

- `kind` 是 `diagnostic` 或 `metric`。
- 可以用 `Content-Encoding: gzip` 壓縮。解壓後最多 1 MB，超過回應 413。
- 每個通行證每天最多 20 次，超過回應 429。
- 成功回應 204。

## 登入

登入後的請求要同時帶 `X-App-Token` 和 `Authorization: Bearer {access_token}`。

登入成功的回應：

```json
{
  "data": {
    "access_token": "...",
    "access_expires_at": "2026-12-17T08:00:00Z",
    "refresh_token": "...",
    "refresh_expires_at": "2027-03-17T07:00:00Z",
    "user": { "id": 12, "display_name": "王小明" },
    "is_new": false
  }
}
```

- access token 1 小時後失效，refresh token 90 天後失效。
- 這個 Email 已經有帳號時回應 409，錯誤碼是 `account_exists`。請使用者用原本的方式登入，再到網站綁定。
- 帳號停用時回應 403，錯誤碼是 `account_disabled`。
- 登入的 App 會出現在網站的「登入裝置」，名稱是 iPhone App 或 Android App。網站登出這台裝置後，App 的 token 會失效。

### Apple 登入

`POST /app/auth/apple`

```json
{ "identity_token": "...", "nonce": "原始 nonce", "name": "王小明", "client": "ios" }
```

- `nonce` 傳原始值。給 Apple 的是它的 SHA-256 十六進位字串。
- 每個 nonce 只能用一次。
- `name` 只有第一次登入時 Apple 會給，沒有就不傳。
- token 無效時回應 401，錯誤碼是 `apple_token_invalid`。

### Google 和 GitHub 登入

1. App 產生 PKCE 的 `code_verifier`，長度 43 到 128 個字元。
2. 呼叫 `POST /app/auth/{provider}/start`，`provider` 是 `google` 或 `github`。

```json
{ "code_challenge": "...", "code_challenge_method": "S256", "client": "ios", "return": "scheme" }
```

3. 用 `ASWebAuthenticationSession` 或 Custom Tabs 開啟回應的 `authorize_url`。
4. 登入完成後會轉到 `tw.dashboard.app://auth?code=...`。`return` 設 `link` 時改轉到 `https://dashboard.tw/app/auth/done?code=...`。
5. 失敗時沒有 `code`，改帶 `error`。值是 `cancelled`、`failed`、`too_new`、`account_exists` 或 `disabled`。
6. 呼叫 `POST /app/auth/exchange` 換 token。

```json
{ "code": "...", "code_verifier": "..." }
```

`code` 60 秒內有效，只能用一次。過期或 `code_verifier` 不符時回應 400，錯誤碼是 `invalid_code`。

### 更新 token

`POST /app/auth/refresh`

```json
{ "refresh_token": "..." }
```

- 每次都會換一組新的 refresh token，舊的不能再用。
- 用到已經換掉的 refresh token 時，這次登入的所有 token 都會失效。
- 失效時回應 401，錯誤碼是 `refresh_invalid`。請使用者重新登入。

### 登出

`POST /app/auth/logout`，帶 Bearer token。成功回應 204。

## 帳號

帶 Bearer token 時只能用這些 API：

- `GET /me`、`GET /me/account`
- `GET /me/preferences`、`PUT /me/preferences`
- `DELETE /me`

其他帳號功能回應 403，請使用者到網站操作。

### 使用者設定

`GET /me/preferences` 沒有設定時回傳 `{ "data": null }`。

```json
{
  "data": {
    "county_code": "64000",
    "hidden_topics": ["power-load-today"],
    "overview_style": "groups",
    "shows_popular": true,
    "pin_order": ["quake-max-intensity-by-county", "county-forecast"],
    "pin_folders": [
      { "id": "3F2A9C1E-6B7D-4E2A-9F10-2C5B8D7E6A41", "name": "通勤", "slugs": ["rail-alert-list"] }
    ],
    "updated_at": "2026-12-17T07:00:00.123456Z",
    "updated_by": "ios"
  }
}
```

沒設定過的 `overview_style`、`shows_popular`、`pin_order`、`pin_folders` 會回 `null`。

`PUT /me/preferences`：

```json
{ "county_code": "64000", "hidden_topics": [], "pin_order": [], "if_updated_at": "2026-12-17T07:00:00.123456Z" }
```

- `if_updated_at` 傳上次讀到的 `updated_at`。第一次儲存時傳 `null`。
- 和伺服器上的不同時回應 409，錯誤碼是 `conflict`，`data` 是目前的設定。
- `county_code` 和 `hidden_topics` 每次都要帶。沒帶就會清掉。
- `county_code` 是 22 縣市代碼之一，可以是 `null`。`hidden_topics` 是首頁要隱藏的卡片代碼，有不存在的代碼時回應 400。
- 縣市改變時，這個帳號所有裝置的通知縣市都會更新。

`overview_style`、`shows_popular`、`pin_order`、`pin_folders` 可以不帶：

- 沒帶的欄位保留原本的值。
- 帶 `null` 回到預設。帶 `[]` 是清空。
- `overview_style` 只能是 `groups`、`folders`、`categories`。
- `pin_folders` 最多 20 個。`id` 由 App 產生，不能重複。`name` 去掉前後空白後是 1 到 20 個字。
- 同一個主題不能出現在兩個資料夾，也不能同時在 `pin_order` 和資料夾裡。
- 不存在的主題代碼會直接略過。
- 驗證失敗時回應 400，錯誤碼是 `invalid_overview_style` 或 `invalid_pin_folders`。

### 刪除帳號

`DELETE /me`

```json
{ "email": "帳號的 Email" }
```

- 帳號有 Email 時要傳，沒有時傳 `{ "confirm": true }`。
- 要在 5 分鐘內登入過。超過時回應 403，錯誤碼是 `reauth_required`。請使用者重新登入再刪除。
- 成功回應 204。設定、App 的 token 和連結的裝置會一起刪除。

## 推播內容

iOS 的通知：

```json
{
  "aps": {
    "alert": { "title": "...", "body": "..." },
    "sound": "default",
    "interruption-level": "active",
    "thread-id": "aqi-high"
  },
  "template": "aqi-high",
  "component": "aqi-by-county",
  "county": "64000"
}
```

- `interruption-level` 是 `active`，聲音用系統預設。
- `thread-id` 是通知代碼，同一種通知會疊在一起。
- `template` 是通知代碼。
- `component` 是元件代碼。點開通知時用它開啟對應的主題。
- `county` 是五位數縣市代碼。只有依縣市的通知才有，全國通知沒有這個欄位。
- 測試通知只有 `template`，值是 `test`。

安卓的通知：

- `channel_id` 和 `data.template` 都是通知代碼。App 要為每個通知代碼建立同名的通知頻道。
- `data.component` 和 `data.county` 的意思和 iOS 一樣。

## 鐵路通阻

`GET /rail/alerts`

回傳目前生效的臺鐵和高鐵通阻公告。這個 API 不用帶 `X-App-Token`。沒有公告時回空陣列。

排序是 `major` 在前，再依發布時間由新到舊。第一則就是最重要的。

| 欄位 | 說明 |
|---|---|
| `id` | 業者加上通阻代碼，例如 `TRA:8ae4cac2…` |
| `operator` | `臺鐵` 或 `高鐵` |
| `line` | 路線，有多條時用頓號串起來。沒有時是 `null` |
| `section` | 區間，例如 `大武至瀧溪`。只有一站時是站名。沒有時是 `null` |
| `summary` | 簡短狀態，例如 `路線不通`、`停駛`、`單線雙向行車`、`列車延誤` |
| `severity` | `major` 是重大，`caution` 是需要注意 |
| `reason` | 原因，可能是 `null` |
| `title`、`description` | 公告原文 |
| `starts_at`、`ends_at`、`published_at` | 時間，可能是 `null` |

`severity` 的判斷：

- `major`：路線不通、停止營運、中斷、停駛。
- `caution`：單線雙向、慢行、延誤，和其他公告。

## 天氣

`GET /weather/{county}`
`GET /weather/{county}?town={鄉鎮代碼}`

回傳一個縣市的天氣。`town` 是 8 碼的鄉鎮代碼，例如 `66000060`，可以從 `GET /towns` 取得。沒帶 `town` 時用縣市政府所在的鄉鎮。

縣市代碼或鄉鎮代碼錯誤時回 400。鄉鎮不在這個縣市也回 400。

| 欄位 | 說明 |
|---|---|
| `county`、`county_name` | 縣市 |
| `town`、`town_name` | 逐時和每天預報用的鄉鎮 |
| `now.temp`、`now.observed_at` | 帶 `town` 時是離鄉鎮最近的測站，20 公里內沒有測站時是縣市平地測站的平均。沒有觀測時是 `null` |
| `now.station` | 用到的測站名稱。用縣市平均時是 `null` |
| `now.pressure` | 氣壓，單位是 hPa，測站的選法跟氣溫一樣。沒有觀測時是 `null` |
| `periods` | 縣市預報，接下來三個 12 小時時段 |
| `hourly` | 鄉鎮預報，從現在這個整點起每小時一格，最多 48 格。天氣現象、降雨機率和風是所屬 3 小時時段的值 |
| `daily` | 鄉鎮一週預報，從今天起 7 天 |

- `wx_code` 是氣象署的兩位數代碼字串，例如 `"03"`。
- `daily` 的 `wx`、`wx_code`、`pop`、`uvi` 取白天時段。`min_t`、`max_t` 是當天各時段的最低和最高。
- 氣象署沒給的欄位是 `null`。
- `meta.updated_at` 是資料最後更新的時間。
- 快取標頭是 `max-age=120, stale-while-revalidate=600`。

## 空品測站

`GET /air/stations?county={縣市代碼}`

回傳一個縣市各空品測站的最新觀測：

```json
{
  "data": {
    "county": "66000",
    "stations": [
      {
        "site_id": 30, "name": "大里", "observed_at": "2026-12-22T19:00:00+08:00",
        "aqi": 60, "status": "普通", "pollutant": "細懸浮微粒",
        "pm25": 13, "pm25_avg": 15.7, "pm10": 25, "pm10_avg": 27,
        "o3": 41, "o3_8hr": 48, "no2": 13, "so2": 0.6, "co": 0.39, "co_8hr": 0.3
      }
    ]
  },
  "meta": { "updated_at": "2026-12-22T19:25:01+08:00", "stale": false }
}
```

- `pm25`、`pm10` 的單位是 μg/m³。`o3`、`no2`、`so2` 是 ppb。`co` 是 ppm。
- 測站沒有的數值是 `null`。`0` 是真的測到 0。
- 沒有主要污染物時，`pollutant` 是 `null`。
- 順序是 AQI 高到低，沒有 AQI 的排最後，同分照站名。
- 縣市沒有測站時，`stations` 是空陣列。
- 沒帶縣市或縣市代碼不存在時回 400 `invalid_county`。
- `meta.updated_at` 是資料最後更新的時間。
- 觀測超過 3 小時沒有更新時，`meta.stale` 是 `true`。
- 快取標頭是 `max-age=60, stale-while-revalidate=300`。資料延遲時是 `max-age=10`。

## 每日早報

`GET /notifications/digest` 回傳可以選的項目和時間：

```json
{ "data": { "items": [{ "key": "temp", "name": "氣溫" }, …], "times": ["05:00", "05:30", …, "10:00"] } }
```

`PUT /devices/{id}/digest` 存設定：

```json
{ "enabled": true, "time": "07:00", "items": ["temp", "weather", "rain", "aqi"] }
```

- 項目有 `temp`、`weather`、`rain`、`aqi`、`uv`，至少選一項。
- `time` 只接受 `times` 裡的值，是臺灣時間。
- 裝置不存在時回 404 `device_not_found`。刪除裝置時，早報設定也會刪掉。
- 到了設定的時間，用裝置註冊的縣市送一則通知。沒有縣市的裝置不送。
- 標題是「臺中市早安」。內文例如「今天 18 到 25 度，多雲。降雨機率 20%。空氣品質良好。紫外線中量。」
- 抓不到的項目會略過。全部都抓不到就不送。
- 通知的 `thread-id` 是 `digest`。

## 天氣變化

通知清單裡的 `weather-change` 是天氣變化通知。訂閱方式和其他通知一樣。

- 每天晚上 8 點，用裝置註冊的縣市比對今天和明天的預報。沒有縣市的裝置不送。
- 一台裝置一天最多一則。照順序挑第一個成立的條件：
  1. 明天最低溫 10 度以下。標題「明天很冷」，內文「臺北市明天最低 9°。」
  2. 今天降雨機率低於 30%，明天降雨機率 60% 以上。標題「明天可能下雨」，內文「臺北市明天降雨機率 70%。」
  3. 明天最高溫比今天高或低 5 度以上。標題「明天比今天熱 6 度」或「明天比今天冷 6 度」，內文「臺北市明天最高 26°，多雲。」
- 都不成立就不送。預報缺資料時，那個條件不算成立。
- 通知的 `template` 和 `thread-id` 是 `weather-change`，`county` 是縣市代碼，沒有 `component`。點開時打開天氣分頁。

`GET /notifications/weather-change?county=66000` 查這個縣市照目前的預報會送什麼，任何時間都可以查：

```json
{ "data": { "county": "66000", "status": "send", "title": "明天比今天熱 5 度", "body": "臺中市明天最高 27°，晴時多雲。" } }
```

- `status` 是 `send` 時會送，`none` 不會送，`unavailable` 是預報資料不夠。
- 只有 `send` 有 `title` 和 `body`，文字和推播一樣。
- 已經有條件成立時，就算缺其他資料也是 `send`。
- 通知停用時是 `none`。
- 沒帶縣市或縣市代碼不存在時回 400 `invalid_county`。
- 結果快取 5 分鐘。預報更新後結果可能會變。

## 停水即時動態

`POST /app/push/live-activity`，成功回 204。

開始用的 token，一台裝置一個，新的會蓋掉舊的：

```json
{ "device_id": "…", "kind": "start", "token": "…" }
```

每個動態自己的更新 token：

```json
{ "device_id": "…", "kind": "update", "activity_id": "…", "outage_id": "twc:12345", "token": "…" }
```

- 裝置註冊的縣市有停水時，後端用開始 token 送 `event: "start"`。停水開始前 3 小時會先開始，狀態是 `scheduled`。
- `attributes-type` 是 `WaterOutageAttributes`，`attributes` 是 `{ "outage_id": "…" }`。
- `content-state` 是 `{ "area", "reason", "starts_at", "ends_at", "status" }`。時間是 Unix 秒數，`status` 是 `scheduled`、`outage` 或 `restored`。
- 停水資訊有變時，用更新 token 送 `event: "update"`。
- 復水或取消時送 `event: "end"`，`status` 是 `restored`，一小時後消失。
- 一台裝置同時最多 2 個。只用台灣自來水和臺北自來水的資料。
- 沒有收到更新 token 的動態，後端沒辦法更新或結束它。開始時會帶 `stale-date`，是預計復水後一小時。

## 天氣警特報清單

`GET /components/weather-warning-list/data?county={縣市代碼}`

回傳這個縣市目前生效中的警特報，一種一筆。`x` 是名稱，例如「陸上強風特報」。`extra` 有：

| 欄位 | 說明 |
|---|---|
| `phenomena` | 現象，例如「陸上強風」 |
| `significance` | 「警報」或「特報」 |
| `starts_at` | 生效時間 |
| `ends_at` | 結束時間。氣象署沒給時不會有這個欄位 |

- 資料來源和連結在 `meta.sources`。每一則警特報沒有個別的連結。
- 沒有生效中的警特報時，`data` 是空陣列。

## 上架前檢查

- 正式主機的 `APP_ATTEST_ALLOW_DEV` 改成 `false`，重啟後端。
- App 的 `aps-environment` 改成 `production`。
- Release 版註冊裝置時 `sandbox` 要是 `false`。
- 用 TestFlight 裝一次，確認拿得到通行證和推播。

## 保存期限

- 裝置 90 天沒有呼叫 `PUT /devices/{id}` 或設定訂閱就會刪除。App 每次開啟時呼叫一次註冊裝置。
- 送出紀錄和診斷資料保留 30 天。
- 登入的 App 90 天沒有更新 token 就要重新登入。
- 不保存 IP，診斷資料不和裝置代碼連在一起。
