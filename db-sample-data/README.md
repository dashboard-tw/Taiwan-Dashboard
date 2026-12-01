# 範例資料

`sample.sql.gz` 讓本機啟動後就有畫面可以看。

## 內容

| 種類 | 說明 |
|---|---|
| 參考資料 | 測站、水庫、學校、醫療院所、觀光景點等地點與基本資料 |
| 最新數值 | 各資料集最新的一筆，例如目前的空氣品質、雨量與水庫蓄水 |

全部來自政府開放資料，沒有使用者、API 憑證或使用紀錄。

範例不含歷史資料。啟動 worker 後才會開始累積。

## 用 Docker 啟動

第一次用 Docker 啟動時會自動載入。不想載入的話，在 `docker/.env` 加上：

```bash
LOAD_SAMPLE_DATA=false
```

## 手動載入

先建好資料表，再匯入範例資料：

```bash
cd Taiwan-Dashboard-BE
export DATABASE_URL="postgres://postgres:devpassword@localhost:5433/taiwan_dashboard?sslmode=disable"
go run ./cmd/dashboardtw migrate up
gunzip -c ../db-sample-data/sample.sql.gz | psql "$DATABASE_URL"
```

資料庫連線的設定見 [README 的快速開始](../README.md#快速開始)。

## 授權

範例資料依各機關的授權條款使用，多數為[政府資料開放授權條款－第 1 版](https://data.gov.tw/license)。
