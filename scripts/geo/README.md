# 縣市界線資料

網站的縣市地圖、縣市篩選與各縣市統計，都用同一份縣市界線。

`Taiwan-Dashboard-BE/migrations/00003_seed_counties.sql` 是用這個資料夾的 `county-seed.sql` 產生的。

## 資料來源

| 項目 | 內容 |
|---|---|
| 資料集 | [直轄市、縣市界線(TWD97經緯度)](https://data.gov.tw/dataset/7442) |
| 提供機關 | 內政部國土測繪中心 |
| 版本 | `COUNTY_MOI_1140318`（民國 114 年 3 月 18 日） |
| 授權 | 政府資料開放授權條款－第 1 版 |
| 座標系統 | TWD97 經緯度，與 WGS84 相差不到 1 公尺，直接當成 EPSG:4326 |

## 重新產生

內政部更新界線時才需要。需要 PostGIS 3.4 以上，在 PowerShell 執行：

1. 下載 SHP 版本並解壓縮到一個空資料夾
2. 設定 `DATABASE_URL`，指到要匯入的資料庫
3. 在解壓縮的資料夾裡，匯入到暫存 schema：

```powershell
psql -c "DROP SCHEMA IF EXISTS import_tmp CASCADE; CREATE SCHEMA import_tmp;" -d $env:DATABASE_URL
```

```powershell
shp2pgsql -s 4326 -W UTF-8 -g geom COUNTY_MOI_1140318.shp import_tmp.county | psql -q -v ON_ERROR_STOP=1 -d $env:DATABASE_URL
```

4. 產生 INSERT 內容，放進一個新的 migration。不要修改已經套用的 `00003`：

```powershell
psql -tA -f scripts\geo\county-seed.sql -d $env:DATABASE_URL
```

5. 清除暫存 schema：

```powershell
psql -c "DROP SCHEMA import_tmp CASCADE;" -d $env:DATABASE_URL
```

## 村里界線

`Taiwan-Dashboard-BE/migrations/00142_village.sql` 用同樣的方法產生。

| 項目 | 內容 |
|---|---|
| 資料集 | [村里界圖(TWD97經緯度)](https://data.gov.tw/dataset/7438) |
| 提供機關 | 內政部國土測繪中心 |
| 版本 | `VILLAGE_NLSC_1151126`（民國 115 年 11 月 26 日） |
| 授權 | 政府資料開放授權條款－第 1 版 |

壓縮檔裡還有 `Village_Sanhe.shp`，是屏東縣瑪家鄉三和村，要一起匯入：

```powershell
shp2pgsql -s 4326 -W UTF-8 -g geom VILLAGE_NLSC_1151126.shp import_tmp.village | psql -q -v ON_ERROR_STOP=1 -d $env:DATABASE_URL
```

```powershell
shp2pgsql -a -s 4326 -W UTF-8 -g geom Village_Sanhe.shp import_tmp.village | psql -q -v ON_ERROR_STOP=1 -d $env:DATABASE_URL
```

```powershell
psql -tA -f scripts\geo\village-seed.sql -d $env:DATABASE_URL
```

沒有村里代碼的未編定區域不匯入。

## 地形圖磚

地圖的 3D 地形用內政部 20 公尺網格數值地形模型產生。

| 項目 | 內容 |
|---|---|
| 資料集 | [內政部20公尺網格數值地形模型資料](https://data.gov.tw/dataset/35430) |
| 提供機關 | 內政部 |
| 檔案 | 不分幅_全台及澎湖DEM 的 `dem_20m.tif` |
| 授權 | 政府資料開放授權條款－第 1 版 |

在 backend 資料夾執行：

```powershell
go run ./cmd/terraintiles -in dem_20m.tif -tfw dem_20m.tfw -out terrain -maxzoom 11
```

輸出的 `terrain` 資料夾放在網站資料夾旁邊。網站從 `/assets/terrain/` 提供圖磚，海面沒有檔案時回傳高度 0 的圖磚。
