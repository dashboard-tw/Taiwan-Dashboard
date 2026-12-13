# 資料來源

每個子資料夾是一個資料來源的管線，由 worker 定期執行。排程寫在 `internal/cli/worker.go`。

- 資料集 id：開放資料 API 與元件設定使用的名稱
- 頻率：worker 抓取的間隔，配合來源的更新時間
- 一天一次以下的管線失敗時，會在 1、3、6、12 小時後重試，之後每天重試，直到成功或到下一次排程
- 新增資料來源的步驟見[參與開發](../../../CONTRIBUTING.md#新增資料集)


| 資料集 id | 資料夾 | 來源 | 頻率 |
|---|---|---|---|
| `aqi_obs` | `aqi/` | 環境部 空氣品質指標（AQI）`aqx_p_432` | 每小時 |
| `uv_obs` | `aqi/` | 環境部 紫外線即時監測資料 `uv_s_01` | 每小時 |
| `aqi_forecast` | `aqi/` | 環境部 空氣品質預報資料 `aqf_p_01` | 每小時 |
| `reservoir_ref` | `reservoir/` | 水利署 水庫每日營運狀況、水庫基本資料 | 每日 |
| `reservoir_obs` | `reservoir/` | 水利署 水庫水情資料 | 每 2 小時 |
| `river_station` | `river/` | 水利署 河川水位測站站況（含警戒水位） | 每週 |
| `river_level` | `river/` | 水利署 即時水位資料 | 每 15 分鐘 |
| `water_outage` | `outage/` | 台灣自來水 停水資訊 | 每小時 |
| `water_outage_taipei` | `outage/` | 臺北自來水事業處 停水公告 | 每小時 |
| `power_outage` | `outage/` | 台電 電力維生管線災情資訊 `d006012`（災害期間） | 每小時 |
| `earthquake` | `earthquake/` | 中央氣象署 顯著有感地震報告 `E-A0015-001` | 每分鐘 |
| `earthquake_local` | `earthquake/` | 中央氣象署 小區域有感地震報告 `E-A0016-001` | 每分鐘 |
| `tsunami` | `earthquake/` | 中央氣象署 海嘯資訊 `E-A0014-001` | 每分鐘 |
| `typhoon_track` | `weather/` | 中央氣象署 熱帶氣旋路徑 `W-C0034-005` | 每小時 |
| `typhoon_warning` | `weather/` | 中央氣象署 颱風警報 `W-C0034-001` | 每分鐘 |
| `weather_warning` | `weather/` | 中央氣象署 各縣市天氣警特報 `W-C0033-001` | 每分鐘 |
| `rain_obs` | `weather/` | 中央氣象署 自動雨量站雨量 `O-A0002-001` | 每 10 分鐘 |
| `weather_obs` | `weather/` | 中央氣象署 自動氣象站 `O-A0001-001` 與現在天氣觀測 `O-A0003-001`（合併） | 每 10 分鐘 |
| `county_forecast` | `weather/` | 中央氣象署 今明 36 小時天氣預報 `F-C0032-001` | 每小時 |
| `town_forecast` | `weather/` | 中央氣象署 鄉鎮未來 3 天天氣預報 `F-D0047-093`（22 縣市一次抓，結束兩天後刪除） | 每 3 小時 |
| `town_forecast_week` | `weather/` | 中央氣象署 鄉鎮未來 1 週天氣預報 `F-D0047-093`（含紫外線指數，結束兩天後刪除） | 每 6 小時 |
| `tide_forecast` | `weather/` | 中央氣象署 潮汐預報 `F-A0021-001`（未來一個月，兩天前的刪除） | 每週 |
| `sun_moon` | `weather/` | 中央氣象署 日出日沒 `A-B0062-001` 與月出月沒 `A-B0063-001`（未來 30 天） | 每週 |
| `weather_advisory` | `weather/` | 中央氣象署 低溫特報 `W-C0033-004`、高溫資訊 `W-C0033-005`、濃霧特報 `W-C0033-010` | 每 30 分鐘 |
| `health_weather` | `weather/` | 中央氣象署 健康氣象：熱傷害 `M-A0085-001`、冷傷害 `F-A0085-002`、溫差提醒 `F-A0085-004`（結束兩天後刪除） | 每 6 小時 |
| `climate` | `weather/` | 中央氣象署 有人氣象站月平年值 `C-B0027-001` 與今年每日雨量 `C-B0025-001` | 每天 |
| `marine_obs` | `weather/` | 中央氣象署 浮標站與潮位站海況 `O-B0075-001`，測站座標取自氣象署網站的測站清單（保留兩天） | 每 2 小時 |
| `foreign_resident` | `population/` | 內政部統計處 外僑居留人數（按區域別國籍別分，最近五年） | 每月（來源每年） |
| `school_students` | `school/` | 教育部統計處 國小、國中、高中職校別資料，彙總成各縣市班級數、學生數、教師數 | 每月（來源每學年） |
| `crime_month` | `crime/` | 內政部統計處 刑事案件發生件數（按機關別分，各縣市警察局、各案類，最近兩年） | 每週（來源每月） |
| `er_crowding` | `resources/` | 健保署 急診轉住院暫留急診超過 48 小時案件比率（每季、每家醫院） | 每月（來源每季） |
| `nhi_indicator` | `nhi/` | 健保署 醫療品質指標：檢傷分級急診轉入病房、安寧意願、基層抗生素使用率、健檢普及率（每季、每家院所） | 每月（來源每季） |
| `imaging_device` | `nhi/` | 健保署 醫院 CT、MRI 設備廠牌、型號、機齡 | 每月（來源不定期） |
| `self_pay_item` | `nhi/` | 健保署 民眾自付差額特材各院所收費 | 每週 |
| `home_care` | `nhi/` | 健保署 居家醫療整合照護計畫參與院所 | 每週 |
| `unemp_county` | `stats/` | 主計總處 人力資源調查縣市別失業率（年、半年） | 每週（來源每半年） |
| `wage_month` | `stats/` | 主計總處 受僱員工每人每月總薪資（各行業、男女） | 每週（來源每月） |
| `occ_injury` | `stats/` | 勞動部 重大職業災害（最近三個年度） | 每週 |
| `tax_revenue` | `stats/` | 財政部 賦稅收入實徵淨額（每月按稅目、每年按縣市） | 每週（來源每月） |
| `aed` | `stats/` | 衛福部 AED 設置地點 | 每週 |
| `public_toilet` | `stats/` | 環境部 全國公廁建檔資料 | 每月 |
| `library` | `stats/` | 國立公共資訊圖書館 公共圖書館基本資料 | 每月 |
| `sports_venue` | `stats/` | 運動部 全國運動場館 | 每月 |
| `building_permit` | `stats/` | 內政部統計處 核發建造執照（各縣市每月） | 每週（來源每月） |
| `company_county` | `stats/` | 經濟部商業發展署 公司登記家數異動（各縣市每月，最近三年，只下載還沒有的月份） | 每天（來源每月） |
| `low_income` | `stats/` | 衛福部 低收入戶及中低收入戶戶數與人數 | 每月（來源每年） |
| `welfare_facility` | `stats/` | 衛福部 社會福利機構 | 每月 |
| `parental_leave` | `stats/` | 勞保局 就業保險育嬰留職停薪津貼核付（按性別） | 每月（來源每月） |
| `death_cause` | `stats/` | 衛福部 死因統計 138 分類（按縣市，最近五年） | 每月（來源每年） |
| `cancer_incidence` | `stats/` | 國健署 癌症發生統計（縣市、性別、癌別） | 每月（來源每年） |
| `car_park` | `transit/` | TDX 路外停車場與總車位數 | 每月 |
| `bus_stop` | `transit/` | TDX 市區公車站牌 | 每月 |
| `market_daily` | `stats/` | 期交所每日外幣參考匯率、證交所加權指數（逐日累積） | 每天 |
| `trade` | `stats/` | 財政部 進出口貿易值（總額與各國別） | 每週（來源每月） |
| `industry_stat` | `stats/` | 經濟部 工業生產指數與外銷訂單 | 每週（來源每月） |
| `visitor_arrival` | `stats/` | 觀光署 來台旅客國籍統計 | 每月（來源每年） |
| `crop_output` | `stats/` | 農業部 農產品生產量值 | 每月（來源每年） |
| `election` | `stats/` | 中選會 選舉資料庫：總統、立委（政黨票與區域）、縣市長、縣市議員（全國、縣市與鄉鎮市區） | 每月 |
| `referendum` | `stats/` | 中選會 全國性公民投票計票結果（全國與各縣市） | 每月 |
| `protection_case` | `stats/` | 衛福部 家庭暴力與兒少保護通報（彙總到縣市、性別、關係） | 每月（來源每年） |
| `fishery` | `stats/` | 農業部 漁業生產量（按縣市、漁業別） | 每月（來源每年） |
| `election_live` | `stats/` | 中選會 選舉日縣市長即時開票（投票日起三天內每分鐘） | 每分鐘（只在選舉期間） |
| `drug_claim` | `nhi/` | 健保署 健保藥品申報量（依分類分組加總，每年） | 每月（來源每月更新年檔） |
| `wind_layer` | `weather/` | 中央氣象署 WRF 數值預報 `M-A0061`（GRIB2，只讀 10 公尺風，保留 30 天） | 每小時 |
| `radar_image` | `weather/` | 中央氣象署 雷達合成回波圖 `O-A0058-003`（存成檔案，保留 30 天） | 每 5 分鐘 |
| `enso_month` | `enso/` | 美國 NOAA 氣候預測中心 Niño 3.4 每月海溫與距平 `sstoi.indices` | 每週（來源每月） |
| `sst_anom_layer` | `enso/` | NASA JPL MUR 海溫距平，由 NASA GIBS 取每月 15 日的圖磚拼成全球影像，保留 24 個月 | 每天檢查（來源每月） |
| `satellite_gp` | `celestrak/` | CelesTrak 運作中衛星的軌道根數 OMM JSON，不在資料集 API | 每 6 小時，收到錯誤不重試 |
| `satellite_cat` | `celestrak/` | CelesTrak 衛星目錄 `satcat.csv`，只留在地球軌道上的物體，不在資料集 API | 每天，收到錯誤不重試 |
| `current_layer` | `enso/` | Open-Meteo 海洋 API 的表層海流，全球每 3 度一點，南北緯 75 度以內，編成 u、v 影像，保留 3 天 | 每天 |
| `satellite_image` | `weather/` | 中央氣象署 衛星雲圖 `O-B0032-002`（存成檔案，保留 30 天） | 每 5 分鐘 |
| `radar_layer` | `weather/` | 中央氣象署 雷達合成回波格點 `O-A0059-001`（自己上色成地圖圖層，保留 30 天） | 每 5 分鐘 |
| `cloud_layer` | `weather/` | NASA GIBS 向日葵衛星紅外線 Band 13 圖磚（拼接後畫成雲，保留 30 天） | 每 5 分鐘 |
| `disaster_alert` | `alerts/` | 國家災害防救科技中心 民生示警（土石流、淹水、淹水感測、道路封閉、水庫放流） | 每 15 分鐘 |
| `work_closure` | `alerts/` | 人事行政總處 天然災害停止上班及上課情形 | 每 30 分鐘 |
| `freeway_section` | `traffic/` | 高速公路局 路段與線形 | 每週 |
| `freeway_traffic` | `traffic/` | 高速公路局 路段旅行速率 | 每 15 分鐘 |
| `fuel_price` | `fuel/` | 台灣中油 汽柴油歷史牌價 | 每天 |
| `traffic_accident` | `traffic/` | 警政署 A1 類道路交通事故（當年，不存當事人資料） | 每週（來源約每月） |
| `medical_facility` | `resources/` | 健保署 健保特約醫事機構（醫院、診所、藥局五個檔案） | 每週 |
| `ltc_facility` | `resources/` | 衛福部 長照 ABC 據點（不存負責人資料） | 每月 |
| `shelter` | `resources/` | 消防署 避難收容處所 | 每小時 |
| `shelter_report` | `resources/` | 消防署 收容所開設通報（災害期間） | 每 15 分鐘 |
| `population_year` | `population/` | 戶政司 村里戶數、人口數按戶別及性別 `ODRP019`（加總成縣市） | 每月（來源每年） |
| `tourism_attraction` | `tourism/` | 觀光署 觀光資訊資料庫 景點 | 每週 |
| `tourism_hotel` | `tourism/` | 觀光署 觀光資訊資料庫 旅館民宿 | 每週 |
| `river_quality` | `river/` | 環境部 河川水質監測資料 `wqx_p_01`（只取 RPI） | 每週（來源每月） |
| `renewable_month` | `power/` | 能源署 再生能源發電量 | 每週（來源每月） |
| `school` | `school/` | 教育部統計處 國小、國中、高中、大專校院名錄 | 每月（來源每學年） |
| `rail_alert` | `rail/` | TDX 臺鐵與高鐵營運通阻 | 每 2 小時 |
| `tra_station` | `rail/` | TDX 臺鐵車站 | 每月 |
| `tra_live` | `rail/` | TDX 臺鐵列車即時位置與誤點 | 每小時 |
| `bike_station` | `bike/` | TDX 公共自行車站點（15 個縣市） | 每月 |
| `bike_availability` | `bike/` | TDX 公共自行車即時車位 | 每天 8:12、20:12 |
| `vital_month` | `population/` | 戶政司 各村(里)戶籍人口統計月報表 `ODRP010`（出生、死亡、結婚、離婚，加總成縣市） | 每週（來源每月） |
| `childcare_center` | `welfare/` | 衛福部 社會福利機構名冊中的托嬰中心 | 每月 |
| `power_sales` | `power/` | 台電 各縣市住宅、服務業及機關用電統計 `d007012` | 每週（來源每月） |
| `waste` | `waste/` | 環境部 執行機關一般廢棄物產生量 `stat_p_127` | 每週（來源每月） |
| `farm_price` | `agri/` | 農業部 農產品交易行情（果菜、花卉批發市場） | 每天 |
| `food_rejection` | `food/` | 食藥署 邊境查驗不合格食品（不存進口商） | 每週 |
| `fire_incident` | `fire/` | 消防署 火災事件資料（每年一個檔案） | 每月（來源每年） |
| `real_estate` | `housing/` | 內政部 不動產實價登錄，保留最近四季，不存門牌 | 每 3 天（來源每季，每旬補登錄） |
| `fuel_station` | `fuel/` | 台灣中油 加油站服務資訊（不存電話） | 每週 |
| `dengue_daily` | `disease/` | 疾管署 登革熱近 12 個月每日確定病例（只存每天各鄉鎮的病例數） | 每天 |
| `nhi_visit` | `disease/` | 疾管署 健保門診、急診與住院就診人次（類流感、腸病毒、新冠） | 每週（來源每週） |
| `econ_indicator` | `economy/` | 主計總處 消費者物價、失業率，國發會 景氣指標及燈號 | 每週（來源每月） |
| `income_town` | `economy/` | 財政部 綜稅綜合所得總額各縣市鄉鎮村里統計（只存鄉鎮合計） | 每月（來源每年） |
| `shelter_animal` | `animal/` | 農業部 動物認領養（不轉載照片） | 每 12 小時 |
| `shelter_stats` | `animal/` | 農業部 全國公立動物收容所收容處理情形統計 | 每週（來源每月） |
| `airport` | `aviation/` | TDX 機場與航空公司 | 每月 |
| `flight` | `aviation/` | TDX 全國各機場航班動態 | 每 3 小時 |
| `debris_alert` | `debris/` | 農村水保署 土石流及大規模崩塌警戒 | 每 30 分鐘 |
| `flood_sensor` | `flood/` | 水利署 IoW 淹水深度最新資料與基本資料 | 每 30 分鐘 |
| `ev_station` | `ev/` | TDX 電動車充電站 | 每月 |
| `ev_live` | `ev/` | TDX 電動車充電槍即時狀態 | 每天 12:22 |
| `poultry_price` | `agri/` | 農業部 家禽交易行情（雞蛋、白肉雞） | 每天 |
| `hog_trade` | `agri/` | 農業部 毛豬交易行情 | 每天 |
| `power_gen` | `power/` | 台電 各機組發電量即時資訊 | 每 15 分鐘 |
| `power_region` | `power/` | 台電 今日區域別用電情況 `d006019` | 每 15 分鐘 |
| `power_load` | `power/` | 台電 今日系統供需狀況 `d006020` | 每 15 分鐘 |
| `power_peak_daily` | `power/` | 台電 今日系統供需狀況 `d006020` 的昨日尖峰 | 每天 |
| `power_supply_daily` | `power/` | 台電 過去電力供需資訊 | 每月 |
| `power_supply_forecast` | `power/` | 台電 未來二個月電力供需預測 | 每 10 天 |

## TDX 額度

交通部 TDX 的免費會員每分鐘可以呼叫 5 次，每個月另有點數上限。點數用完後，當月會一直回應 `TDX token: HTTP 400`。費率見 [TDX 訂閱收費](https://tdx.transportdata.tw/pricing)。

TDX 管線的排程以每天約 120 次來分配：

| 資料集 | 每次呼叫 | 排程 | 每天 |
|---|---|---|---|
| `rail_alert` | 2 | 每 2 小時 | 24 |
| `tra_live` | 1 | 每小時 | 24 |
| `flight` | 2 | 每 3 小時 | 16 |
| `bike_availability` | 15 | 8:12、20:12 | 30 |
| `ev_live` | 21 | 12:22 | 21 |
| `drought_alert` | `watersupply/` | 水利署 枯旱預警通報 | 每日 |
| `water_use` | `watersupply/` | 水利署 自來水生活用水量 | 每週（來源每年） |
| `water_coverage` | `watersupply/` | 水利署 自來水供水普及率 | 每週（來源每年） |
| `recycling` | `moenvstat/` | 環境部 執行機關資源回收量 `stat_p_132` | 每週（來源每月） |
| `aqi_days` | `moenvstat/` | 環境部 空氣品質指標（AQI）概況 `stat_p_115` | 每週（來源每月） |
| `reservoir_trophic` | `moenvstat/` | 環境部 主要水庫優養指數 `stat_p_124` | 每週（來源每年） |
| `crude_oil` | `energy/` | 能源署 國際原油價格 | 每天 |
| `energy_consumption` | `energy/` | 能源署 國內能源消費月資料 | 每週（來源每月） |
| `dependency` | `population/` | 內政部統計處 依賴人口比率（扶養比、老化指數） | 每週（來源每月） |
| `cdc_weekly` | `disease/` | 疾管署 流感併發重症、腸病毒併發重症、結核病新案 | 每天檢查，有更新才下載 |
| `cpi` | `stats/` | 行政院主計總處 消費者物價基本分類指數（含小類，2015 年起） | 每週（來源每月） |
| `business_count` | `stats/` | 財政部財政資訊中心 各縣市營利事業家數 | 每週（來源每年） |
| `business_tax` | `stats/` | 財政部財政資訊中心 營業稅申報情形（各縣市） | 每週（來源每年） |
| `vehicle_county` | `vehicle/` | 國家發展委員會 交通費用、汽車數及機車數（各縣市每年，逐年累積） | 每週（來源每年） |
| `pollution_complaint` | `moenvcase/` | 環境部 公害陳情案件數 `stat_p_134` | 每週（來源每月） |
| `env_fine_count` | `moenvcase/` | 環境部 地方環保局環保罰鍰次數 `stat_p_136` | 每週（來源每月） |
| `env_fine_amount` | `moenvcase/` | 環境部 地方環保局環保實收罰鍰 `stat_p_138` | 每週（來源每月） |
| `drug_recall` | `consumer/` | 食藥署 回收藥品 | 每天 |
| `food_ad_violation` | `consumer/` | 食藥署 違規食品廣告（不存廠商） | 每天 |
| `product_inspection` | `consumer/` | 標檢局 市場監督檢查案件 | 每週 |
| `labor_violation` | `labor/` | 勞動部 違反勞動法令事業單位公布名單（勞基法、性平法、職安法，最近三年，不存負責人姓名） | 每週 |
| `renewable_county` | `solar/` | 台電 各縣市再生能源別購入情形 `d007011` | 每週（來源每年） |
| `tourism_spot_visitors` | `tourism/` | 觀光署 主要觀光遊憩據點遊客人數月別統計 | 每週（來源每年） |
| `telecom_base_station` | `telecom/` | NCC 行動通信業務基地臺統計數（區分縣市業者） | 每週（來源每月） |
| `factory_industry_county` | `factory/` | 經濟部產業發展署 登記工廠名錄（彙總成各縣市各行業家數，不存明細） | 每週（來源約每月） |
| `factory_operating_county` | `factory/` | 經濟部統計處 工廠校正營運（按縣市別） | 每週（來源每年） |
| `cram_school` | `eduresource/` | 教育部 全國立案短期補習班基本資料（只存縣市與類別家數） | 每週 |
| `kindergarten` | `eduresource/` | 教育部統計處 幼兒園名錄（彙總成縣市公私立家數） | 每週（來源每學年） |
| `job_service_month` | `jobs/` | 勞動力發展署 就業服務人數統計（全國每月新登記求職、求才人數與求供倍數） | 每週 |
| `job_service_year` | `jobs/` | 勞動部 就業服務之求職、求才人數（按職業、辦理單位，每年） | 每週 |
| `culture_event` | `culture/` | 文化部 藝文活動-所有類別（只存未來 60 天） | 每日 |
| `ems_month` | `ems/` | 內政部消防署 消防緊急救護服務（按區域別分，各縣市出勤、送醫、急救原因，最近五年） | 每週（來源每月） |
| `elder_home_county` | `ltcstat/` | 衛福部社家署 老人福利機構名冊（各縣市床位與收容人數） | 每週（來源每半年） |
| `elder_home_history` | `ltcstat/` | 衛福部社家署 老人長期照顧、安養機構概況（104 到 111 年） | 每月（來源不定期） |
| `traffic_enforcement` | `enforcement/` | 內政部警政署 警政統計查詢網 取締酒後駕車件數與交通違規舉發件數（各縣市、違規項目，最近兩年） | 每週（來源每月） |
| `migrant_county` | `migrant/` | 勞動部勞動力發展署 產業及社福移工人數（各縣市按國籍，每年年底） | 每週（來源每年） |
| `migrant_sector` | `migrant/` | 勞動部勞動力發展署 產業及社福移工人數（按產業與看護類別，每年年底） | 每週（來源每年） |
| `library_county` | `library/` | 國立公共資訊圖書館 公共圖書館統計（各縣市借閱冊數、借閱人次、館藏、服務人口，每年） | 每週（來源每年） |
| `groundwater_well` | `groundwater/` | 經濟部水利署 地下水觀測井井況（井位、縣市、分區） | 每週 |
| `groundwater_level` | `groundwater/` | 經濟部水利署 地下水位即時資料（每天存一筆各井水位，保留兩年） | 每天 |
| `land_subsidence` | `groundwater/` | 經濟部水利署 地層下陷 GNSS 監測（各站年度高程變化） | 每週（來源每年） |
| `migration_month` | `population/` | 戶政司 遷入遷出統計表 `ODRP011`（扣除縣市內遷移，加總成縣市） | 每週（來源每月） |
| `invoice_prize_county` | `invoice/` | 財政部財政資訊中心 電子發票中獎落點（各縣市每期各獎別張數，由鄉鎮市區加總） | 每週（來源每兩月） |
| `invoice_prize_industry` | `invoice/` | 財政部財政資訊中心 電子發票中獎落點（各行業每期各獎別張數） | 每週（來源每兩月） |
| `drug_prosecution_month` | `drug/` | 法務部統計處 地方檢察署毒品案件偵查終結件數（全國，按罪名及偵查終結情形） | 每週（來源每月） |
| `agri_disaster_crop` | `agridisaster/` | 農業部農糧署 農作物災害損失（按災害、縣市、作物） | 每週（來源每年） |
| `new_resident_students` | `newresident/` | 教育部統計處 新住民子女就讀國中小學生數（各縣市、父母國籍，每學年） | 每週（來源每年） |
| `pet_population` | `animal/` | 農業部 年度犬貓統計表（各縣市家犬、家貓、遊蕩犬估計數，102 年起） | 每週（來源約兩年） |
| `drinking_water_tap` | `drinkwater/` | 環境部 自來水水質抽驗檢驗結果 `stat_p_122` | 每週（來源每月） |
| `drinking_water_packaged` | `drinkwater/` | 環境部 包裝及盛裝飲用水水源水質抽驗資料 `dws_p_06` | 每週（來源每月） |
| `labor_insurance` | `laborins/` | 勞動部勞工保險局 勞工保險投保人數（按縣市、月投保薪資等級與性別，每年） | 每週（來源每年） |
| `indigenous_population` | `population/` | 原住民族委員會 台閩縣市鄉鎮市區原住民族人口（按性別族別，加總成縣市） | 每週（來源每月） |
| `accident_a2` | `accidenta2/` | 內政部警政署 即時交通事故資料 A2 類（按縣市每月加總件數與受傷人數） | 每週（來源每半個月） |
| 四個主檔 | 1～21 | 每月 | 約 1.3 |

可以另外設定 `TDX_CLIENT_ID_2`、`TDX_CLIENT_SECRET_2`、`TDX_CLIENT_ID_3`、`TDX_CLIENT_SECRET_3`，TDX 管線會分給各帳號，各自計算額度。

| 帳號數 | 帳號 1 | 帳號 2 | 帳號 3 |
|---|---|---|---|
| 1 | 全部 | | |
| 2 | 臺鐵、高鐵、航班 | YouBike、充電站 | |
| 3 | 臺鐵、高鐵 | YouBike | 航班、充電站 |

調整排程前先算好次數。worker 重新啟動時，只會補跑上一個時段還沒成功的管線。

## 測試資料

各管線的 `testdata/` 多數是從開放資料下載的真實資料節錄，另外加上幾筆異常值來測試解析。以下兩個檔案是依官方格式自己寫的：

- `outage/testdata/power.xml`：台電停電資訊，平時沒有資料可以下載
- `aqi/testdata/aqi.json`：環境部空品資料

真實資料依政府資料開放授權條款－第 1 版使用，來源機關包含經濟部水利署、台灣電力公司、環境部、台灣自來水公司、臺北自來水事業處與交通部中央氣象署。
