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
| `scope` | `county` 只送給選了該縣市的裝置，`national` 全部都送 |
| `custom_threshold` | 是否可以自訂門檻 |
| `direction` | `up` 是數值往上跨過門檻時通知，`down` 是往下 |
| `threshold` | 預設門檻 |
| `threshold_min`、`threshold_max` | 可以自訂的範圍 |
| `unit` | 數值的單位 |

## 註冊裝置

`PUT /devices/{id}`

`id` 由 App 產生，用 UUID。重複呼叫會更新資料。

```json
{
  "platform": "ios",
  "token": "推播 token",
  "sandbox": false,
  "app_version": "1.0 (3)",
  "locale": "zh-Hant-TW",
  "county": "63000"
}
```

- `platform` 是 `ios` 或 `android`。
- `sandbox` 只有 iOS 用。Xcode 直接安裝的開發版填 `true`，TestFlight 和 App Store 版填 `false`。
- `county` 是內政部的五位數縣市代碼，可以不填。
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

## 推播內容

iOS 的通知：

- `interruption-level` 是 `active`，聲音用系統預設。
- `thread-id` 是通知代碼，同一種通知會疊在一起。
- 自訂欄位 `template` 也是通知代碼，點開通知時可以用它決定開哪一頁。

安卓的通知：

- `channel_id` 和 `data.template` 都是通知代碼。App 要為每個通知代碼建立同名的通知頻道。

## 保存期限

- 裝置 90 天沒有呼叫 `PUT /devices/{id}` 或設定訂閱就會刪除。App 每次開啟時呼叫一次註冊裝置。
- 送出紀錄和診斷資料保留 30 天。
- 不保存 IP，診斷資料不和裝置代碼連在一起。
