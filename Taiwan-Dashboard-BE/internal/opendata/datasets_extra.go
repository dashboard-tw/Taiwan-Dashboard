// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package opendata

var extraTopics = map[string]string{
	"ems_month": "medical", "elder_home_county": "society", "traffic_enforcement": "transport",
	"migrant_county": "labor", "library_county": "facility", "land_subsidence": "environment", "groundwater_level": "environment",
	"migration_month": "population", "invoice_prize_county": "business", "drug_prosecution_month": "society",
	"agri_disaster_crop": "agriculture",
}

func init() {
	for id, t := range extraTopics {
		topicOf[id] = t
	}
}

var monthField = Field{"month", "date", "", "月份，該月 1 日"}

var extraDatasets = []Dataset{
	{
		ID:          "ems_month",
		Description: "內政部消防署的緊急救護統計，各縣市每月、每個項目一筆。kind 是 service 時為出勤與送醫，nontrauma 和 trauma 是急救人數細項。latest 是最新一個月。",
		HasCounty:   true,
		Fields: []Field{
			monthField,
			countyField,
			{"kind", "string", "", "service、nontrauma 或 trauma"},
			{"item", "string", "", "項目"},
			{"value", "integer", "", "數值"},
		},
		LatestSQL: `
			SELECT s.month, s.county_code, s.kind, s.item, s.value FROM data.ems_month s
			 WHERE ` + countyOnly + ` AND s.month = (SELECT max(month) FROM data.ems_month)
			 ORDER BY s.county_code, s.kind, s.item`,
		HistorySQL: history(`s.month, s.county_code, s.kind, s.item, s.value`, `data.ems_month s`, countyOnly,
			dayStart(`s.month`), `s.county_code || s.kind || s.item`),
	},
	{
		ID:          "elder_home_county",
		Description: "社家署的老人福利機構家數、床位與收容人數，每個統計日、每個縣市一筆。area 是縣市代碼，TW 為全國。早年的全國資料沒有床位細項。latest 是最新一期。",
		Fields: []Field{
			{"period", "date", "", "統計截止日"},
			{"area", "string", "", "縣市代碼，TW 為全國"},
			{"homes", "integer", "家", "機構數"},
			{"beds", "integer", "床", "床位數"},
			{"ltc_beds", "integer", "床", "長期照護床位"},
			{"nursing_beds", "integer", "床", "養護床位"},
			{"tube_beds", "integer", "床", "插管床位"},
			{"dementia_beds", "integer", "床", "失智照顧床位"},
			{"settle_beds", "integer", "床", "安養床位"},
			{"residents", "integer", "人", "收容人數"},
		},
		LatestSQL: `
			SELECT s.period, s.area, s.homes, s.beds, s.ltc_beds, s.nursing_beds, s.tube_beds, s.dementia_beds, s.settle_beds,
			       s.residents
			  FROM data.elder_home_county s
			 WHERE ` + noFilter + ` AND s.period = (SELECT max(period) FROM data.elder_home_county)
			 ORDER BY s.area`,
		HistorySQL: history(`s.period, s.area, s.homes, s.beds, s.ltc_beds, s.nursing_beds, s.tube_beds, s.dementia_beds, s.settle_beds,
			       s.residents`, `data.elder_home_county s`, noFilter, dayStart(`s.period`), `s.area`),
	},
	{
		ID:          "traffic_enforcement",
		Description: "警政署的各縣市警察局取締酒駕與交通違規舉發件數，每月、每個縣市、每個項目一筆。不含國道公路警察局。latest 是最新一個月。",
		HasCounty:   true,
		LatestPaged: true,
		Fields: []Field{
			monthField,
			countyField,
			{"item", "string", "", "違規項目，例如酒後駕車、超速"},
			{"cases", "integer", "件", "舉發件數"},
		},
		LatestSQL: listLatest(`s.month, s.county_code, s.item, s.cases`, `data.traffic_enforcement_month s`,
			countyOnly+` AND s.month = (SELECT max(month) FROM data.traffic_enforcement_month)`,
			`s.county_code || s.item`),
		HistorySQL: history(`s.month, s.county_code, s.item, s.cases`, `data.traffic_enforcement_month s`, countyOnly,
			dayStart(`s.month`), `s.county_code || s.item`),
	},
	{
		ID:          "migrant_county",
		Description: "勞動部的各縣市產業及社福移工人數，每年年底、每個縣市、每個國籍一筆。latest 是最新一年。",
		HasCounty:   true,
		Fields: []Field{
			yearField,
			countyField,
			{"nationality", "string", "", "國籍"},
			{"workers", "integer", "人", "移工人數"},
		},
		LatestSQL: `
			SELECT s.year::int, s.county_code, s.nationality, s.workers FROM data.migrant_county s
			 WHERE ` + countyOnly + ` AND s.year = (SELECT max(year) FROM data.migrant_county)
			 ORDER BY s.county_code, s.nationality`,
		HistorySQL: history(`s.year::int, s.county_code, s.nationality, s.workers`, `data.migrant_county s`, countyOnly,
			yearEnd(`s.year`), `s.county_code || s.nationality`),
	},
	{
		ID:          "library_county",
		Description: "國立公共資訊圖書館彙整的各縣市公共圖書館全年統計，每年、每個縣市一筆。含館數、館藏、借閱與推廣活動。latest 是最新一年。",
		HasCounty:   true,
		Fields: []Field{
			yearField,
			countyField,
			{"libraries", "integer", "館", "圖書館數"},
			{"population", "integer", "人", "服務轄區人口"},
			{"books", "integer", "冊", "館藏量"},
			{"borrowers", "integer", "人次", "借閱人次"},
			{"loans", "integer", "冊", "借閱冊數"},
			{"ebook_loans", "integer", "冊", "電子書借閱冊數"},
			{"events", "integer", "場", "推廣活動場次"},
			{"event_attendance", "integer", "人次", "推廣活動參加人次"},
		},
		LatestSQL: `
			SELECT s.year::int, s.county_code, s.libraries, s.population, s.books, s.borrowers, s.loans, s.ebook_loans, s.events,
			       s.event_attendance
			  FROM data.library_county s
			 WHERE ` + countyOnly + ` AND s.year = (SELECT max(year) FROM data.library_county)
			 ORDER BY s.county_code`,
		HistorySQL: history(`s.year::int, s.county_code, s.libraries, s.population, s.books, s.borrowers, s.loans, s.ebook_loans, s.events,
			       s.event_attendance`, `data.library_county s`, countyOnly, yearEnd(`s.year`), `s.county_code::text`),
	},
	{
		ID:          "groundwater_level",
		Description: "水利署地下水觀測井的水位，每口井每天一筆，是抓取當下最近一小時讀數的中位數。官方只提供即時資料，本站從 2026 年 12 月 2 日開始保存。latest 是最近一天。",
		HasCounty:   true,
		LatestPaged: true,
		Fields: []Field{
			{"date", "date", "", "日期"},
			{"well_id", "string", "", "觀測井井號"},
			{"well_name", "string", "", "觀測井名稱"},
			countyField,
			{"zone", "string", "", "地下水分區"},
			{"level_m", "number", "公尺", "水位"},
		},
		LatestSQL: listLatest(`l.date, l.well_id, s.name, s.county_code, s.zone, l.level_m::float8`,
			`data.groundwater_level_daily l JOIN data.groundwater_well s ON s.well_id = l.well_id`,
			countyOnly+` AND l.date = (SELECT max(date) FROM data.groundwater_level_daily)`, `l.well_id::text`),
		HistorySQL: history(`l.date, l.well_id, s.name, s.county_code, s.zone, l.level_m::float8`,
			`data.groundwater_level_daily l JOIN data.groundwater_well s ON s.well_id = l.well_id`, countyOnly,
			dayStart(`l.date`), `l.well_id::text`),
	},
	{
		ID:          "land_subsidence",
		Description: "水利署 GNSS 地層下陷監測站的年度高程，每站每年一筆。rate_cm 是和前一年比的變化，下陷為負數。latest 是最新一年。",
		HasCounty:   true,
		Fields: []Field{
			{"station_id", "string", "", "測站代碼"},
			{"station_name", "string", "", "測站名稱"},
			countyField,
			yearField,
			{"height_m", "number", "公尺", "當年高程中位數"},
			{"obs_days", "integer", "日", "觀測日數"},
			{"rate_cm", "number", "公分", "和前一年比的高程變化"},
		},
		LatestSQL: `
			SELECT s.station_id, s.station_name, s.county_code, s.year, s.height_m::float8, s.obs_days, s.rate_cm::float8
			  FROM data.land_subsidence_gnss s
			 WHERE ` + countyOnly + ` AND s.year = (SELECT max(year) FROM data.land_subsidence_gnss)
			 ORDER BY s.station_id`,
		HistorySQL: history(`s.station_id, s.station_name, s.county_code, s.year, s.height_m::float8, s.obs_days, s.rate_cm::float8`,
			`data.land_subsidence_gnss s`, countyOnly, yearEnd(`s.year`), `s.station_id::text`),
	},
	{
		ID:          "migration_month",
		Description: "內政部戶政司的各縣市遷入與遷出人數，每月、每個縣市一筆。不含同一縣市內的遷移。latest 是最新一個月。",
		HasCounty:   true,
		Fields: []Field{
			monthField,
			countyField,
			{"moved_in", "integer", "人", "遷入人數"},
			{"moved_out", "integer", "人", "遷出人數"},
		},
		LatestSQL: `
			SELECT s.month, s.county_code, s.moved_in, s.moved_out FROM data.migration_month s
			 WHERE ` + countyOnly + ` AND s.month = (SELECT max(month) FROM data.migration_month)
			 ORDER BY s.county_code`,
		HistorySQL: history(`s.month, s.county_code, s.moved_in, s.moved_out`, `data.migration_month s`, countyOnly,
			dayStart(`s.month`), `s.county_code::text`),
	},
	{
		ID:          "invoice_prize_county",
		Description: "財政部的電子發票中獎張數，每期、每個縣市、每個獎別一筆。period 是該期第一個月的 1 日。latest 是最新一期。",
		HasCounty:   true,
		LatestPaged: true,
		Fields: []Field{
			{"period", "date", "", "該期第一個月的 1 日"},
			countyField,
			{"prize_code", "string", "", "獎別代碼，A 是特別獎、0 是特獎、1 是頭獎"},
			{"prize_name", "string", "", "獎別名稱"},
			{"invoices", "integer", "張", "中獎張數"},
		},
		LatestSQL: listLatest(`s.period, s.county_code, s.prize_code, s.prize_name, s.invoices`, `data.invoice_prize_county s`,
			countyOnly+` AND s.period = (SELECT max(period) FROM data.invoice_prize_county)`,
			`s.county_code || s.prize_code`),
		HistorySQL: history(`s.period, s.county_code, s.prize_code, s.prize_name, s.invoices`, `data.invoice_prize_county s`,
			countyOnly, dayStart(`s.period`), `s.county_code || s.prize_code`),
	},
	{
		ID:          "drug_prosecution_month",
		Description: "法務部的全國地方檢察署毒品案件偵查終結件數，每月、每個罪名、每種結果一筆。含合計與各級小計。latest 是最新一個月。",
		Fields: []Field{
			monthField,
			{"offense", "string", "", "罪名"},
			{"outcome", "string", "", "偵查終結情形"},
			{"cases", "integer", "件", "件數"},
		},
		LatestSQL: `
			SELECT s.month, s.offense, s.outcome, s.cases FROM data.drug_prosecution_month s
			 WHERE ` + noFilter + ` AND s.month = (SELECT max(month) FROM data.drug_prosecution_month)
			 ORDER BY s.offense, s.outcome`,
		HistorySQL: history(`s.month, s.offense, s.outcome, s.cases`, `data.drug_prosecution_month s`, noFilter,
			dayStart(`s.month`), `s.offense || '|' || s.outcome`),
	},
	{
		ID:          "agri_disaster_crop",
		Description: "農糧署的農作物災害損失，每年、每次災害、每個縣市、每種作物一筆。value_k 的單位是千元。latest 是最新一年。",
		HasCounty:   true,
		LatestPaged: true,
		Fields: []Field{
			yearField,
			{"disaster", "string", "", "災害名稱"},
			{"kind", "string", "", "災害類別，例如颱風、豪雨、寒害"},
			countyField,
			{"crop", "string", "", "作物"},
			{"month", "integer", "", "最早的發生月份"},
			{"area_ha", "number", "公頃", "受害面積"},
			{"loss_area_ha", "number", "公頃", "損失面積"},
			{"tons", "number", "公噸", "損失量"},
			{"value_k", "number", "千元", "損失金額"},
		},
		LatestSQL: listLatest(`s.year::int, s.disaster, s.kind, s.county_code, s.crop, s.month::int, s.area_ha::float8,
			       s.loss_area_ha::float8, s.tons::float8, s.value_k::float8`, `data.agri_disaster_crop s`,
			countyOnly+` AND s.year = (SELECT max(year) FROM data.agri_disaster_crop)`,
			`s.disaster || '|' || s.county_code || '|' || s.crop`),
		HistorySQL: history(`s.year::int, s.disaster, s.kind, s.county_code, s.crop, s.month::int, s.area_ha::float8,
			       s.loss_area_ha::float8, s.tons::float8, s.value_k::float8`, `data.agri_disaster_crop s`, countyOnly,
			yearEnd(`s.year`), `s.disaster || '|' || s.county_code || '|' || s.crop`),
	},
}
