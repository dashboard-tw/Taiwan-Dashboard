# 參與開發

謝謝你願意參與臺灣儀表板。回報問題、修正文字、補上資料集或改進程式都很歡迎。

## 目錄

- [參與的方式](#參與的方式)
- [回報問題](#回報問題)
- [開發環境](#開發環境)
- [送出修改](#送出修改)
- [送出前的檢查](#送出前的檢查)
- [新增資料集](#新增資料集)
- [慣例](#慣例)
- [授權](#授權)

## 參與的方式

- 回報資料錯誤、網站問題或想看的資料
- 改進說明文件與網站文字
- 修正問題或加入新功能
- 用[開放資料 API](https://dashboard.tw/developers) 做作品，登錄到[應用活化](https://dashboard.tw/showcase/app)
- 到 [Discord](https://discord.gg/gU5gndueZH) 回答其他人的問題

## 回報問題

到 [Issues](https://github.com/dashboard-tw/Taiwan-Dashboard/issues) 建立新的 issue。送出前先搜尋一下，看看有沒有人回報過。

| 類型 | 請附上 |
|---|---|
| 資料有誤 | 網頁連結、看到的數值、官方來源的數值與連結 |
| 網站問題 | 網頁連結、操作步驟、瀏覽器與裝置、截圖 |
| 想新增資料 | 開放資料平臺的連結、更新頻率、想怎麼呈現 |
| 資安問題 | 不要公開回報，請見[資安政策](SECURITY.md) |

## 開發環境

需要 Git、Go、Node.js 與 Docker。版本以 [go.mod](Taiwan-Dashboard-BE/go.mod) 與 CI 設定為準。

最快的方式是用 Docker 啟動整個網站。要邊改邊看，可以只用 Docker 跑資料庫，前後端在本機啟動。兩種方式都寫在 [README 的快速開始](README.md#快速開始)。

需要登入時，用網站上的開發用登入。第一次要先建立管理員：

```bash
cd Taiwan-Dashboard-BE
go run ./cmd/dashboardtw admin create --name 管理員
```

## 送出修改

1. Fork 這個倉庫，從 `main` 開新分支
2. 修改程式。新功能與修正問題都要附上自動化測試
3. 跑過[送出前的檢查](#送出前的檢查)
4. 開 Pull Request，寫下改了什麼、為什麼要改、怎麼測試
5. 介面有改的話，附上修改前後的截圖

一個 Pull Request 只做一件事，比較容易審查。大的修改請先開 issue 討論。

## 送出前的檢查

CI 會跑同樣的檢查，全部通過才能合併。

後端在 `Taiwan-Dashboard-BE/`：

```bash
gofmt -l .
go vet ./...
go test ./...
```

`gofmt -l .` 沒有輸出才算通過。有些測試需要資料庫，沒有設定 `TEST_DATABASE_URL` 時會略過。用 Docker 的資料庫測試：

```bash
export TEST_DATABASE_URL="postgres://postgres:devpassword@localhost:5433/postgres?sslmode=disable"
go test ./...
```

測試會自己建立暫時的資料庫，跑完就刪除。

前端在 `Taiwan-Dashboard-FE/`：

```bash
npm ci
npm run format:check
npm run lint
npm run typecheck
npm test
npm run build
```

格式不對時，用 `npm run format` 自動修正。

每個程式檔開頭都要有授權檔頭。在倉庫根目錄檢查：

```bash
node scripts/license-headers.mjs
```

新檔案缺少檔頭時，加上 `--fix` 自動補上。

## 新增資料集

一個資料集通常包含這幾個部分：

| 部分 | 位置 |
|---|---|
| 資料表 | `Taiwan-Dashboard-BE/migrations/`，新增一個 migration，不要改已經有的 |
| 資料管線與測試 | `Taiwan-Dashboard-BE/internal/sources/` |
| 排程 | `Taiwan-Dashboard-BE/internal/cli/worker.go` |
| 開放資料 API 的欄位說明 | `Taiwan-Dashboard-BE/internal/opendata/` |
| 圖表 | `Taiwan-Dashboard-BE/seed/mvp.json` |
| 資料來源清單 | [Taiwan-Dashboard-BE/internal/sources/README.md](Taiwan-Dashboard-BE/internal/sources/README.md) |

抓取頻率不要比來源更新得快。測試請用 `testdata/` 裡的範例檔，不要在測試中連到外部網站。

## 慣例

- 網站文字用繁體中文，句子簡短
- 網站上用「臺」，機關和公司名稱照原名
- 圖表要標示資料來源
- 不要把金鑰、密碼、主機位址或個人資料放進程式、文件或測試資料
- 程式碼註解只寫必要的說明

## 授權

送出的程式碼會以 [AGPL-3.0](LICENSE) 授權。

參與時請遵守[行為準則](CODE_OF_CONDUCT.md)。
