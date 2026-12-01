// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package opendata

var newTopics = map[string]string{
	"drought_alert": "environment", "water_use": "living",
	"recycling": "environment", "aqi_days": "environment",
	"pollution_complaint": "environment",
	"crude_oil":           "energy", "energy_consumption": "energy", "renewable_county": "energy",
	"dependency": "population", "cdc_weekly": "medical", "drug_recall": "medical",
	"cpi": "business", "business_count": "business",
	"labor_violation": "labor", "vehicle_county": "transport", "tourism_spot_visitors": "tourism",
}

func init() {
	for id, t := range newTopics {
		topicOf[id] = t
	}
}

var yearField = Field{"year", "integer", "", "西元年"}

var newDatasets = []Dataset{
	{
		ID:          "drought_alert",
		Description: "水利署的枯旱預警通報，每次通報、每個供水區一筆。level 是水情等級，level_rank 越大越嚴重。latest 是最近一年的通報。",
		Fields: []Field{
			{"notice_date", "date", "", "通報日期"},
			{"supply_area", "string", "", "供水區"},
			{"level", "string", "", "水情等級，例如水情稍緊、一階限水"},
			{"level_rank", "integer", "", "嚴重程度，0 是水情正常"},
			{"reservoir", "string", "", "相關水庫"},
		},
		LatestSQL: `
			SELECT s.notice_date, s.supply_area, s.level, s.level_rank::int, s.reservoir FROM data.drought_alert s
			 WHERE ` + noFilter + ` AND s.notice_date > current_date - 365
			 ORDER BY s.notice_date DESC, s.supply_area`,
		HistorySQL: history(`s.notice_date, s.supply_area, s.level, s.level_rank::int, s.reservoir`, `data.drought_alert s`, noFilter,
			dayStart(`s.notice_date`), `s.supply_area`),
	},
	{
		ID:          "water_use",
		Description: "水利署的自來水生活用水量，每年、每個縣市一筆。per_person 是每人每日生活用水（公升）。latest 是最新一年。",
		HasCounty:   true,
		Fields: []Field{
			yearField,
			countyField,
			{"consumption", "number", "立方公尺", "生活用水量"},
			{"population", "number", "人", "供水人口"},
			{"per_person", "number", "公升/人/日", "每人每日生活用水"},
		},
		LatestSQL: `
			SELECT s.year::int, s.county_code, s.consumption::float8, s.population::float8, s.per_person::float8
			  FROM data.water_use s
			 WHERE ` + countyOnly + ` AND s.county_code IS NOT NULL AND s.year = (SELECT max(year) FROM data.water_use)
			 ORDER BY s.county_code`,
		HistorySQL: history(`s.year::int, s.county_code, s.consumption::float8, s.population::float8, s.per_person::float8`,
			`data.water_use s`, countyOnly+` AND s.county_code IS NOT NULL`, yearEnd(`s.year`), `s.county_code::text`),
	},
	{
		ID:          "recycling",
		Description: "環境部的執行機關資源回收量（公噸），各縣市每月一筆，依回收物類別分。latest 是最新一個月。",
		HasCounty:   true,
		Fields: []Field{
			{"month", "date", "", "月份（該月 1 日）"},
			countyField,
			{"total_t", "number", "公噸", "總回收量"},
			{"paper_t", "number", "公噸", "紙類"},
			{"metal_t", "number", "公噸", "金屬"},
			{"plastic_t", "number", "公噸", "塑膠"},
			{"glass_t", "number", "公噸", "玻璃"},
		},
		LatestSQL: `
			SELECT s.period, s.county_code, s.total_t::float8, s.paper_t::float8, s.metal_t::float8, s.plastic_t::float8,
			       s.glass_t::float8
			  FROM data.recycling_county s
			 WHERE ` + countyOnly + ` AND s.period_type = 'month'
			   AND s.period = (SELECT max(period) FROM data.recycling_county WHERE period_type = 'month')
			 ORDER BY s.county_code`,
		HistorySQL: history(`s.period, s.county_code, s.total_t::float8, s.paper_t::float8, s.metal_t::float8, s.plastic_t::float8,
			       s.glass_t::float8`, `data.recycling_county s`, countyOnly+` AND s.period_type = 'month'`,
			dayStart(`s.period`), `s.county_code::text`),
	},
	{
		ID:          "aqi_days",
		Description: "環境部的各縣市空氣品質指標概況，每月一筆：測站日數與 AQI 超過 100 的日數比率。latest 是最新一個月。",
		HasCounty:   true,
		Fields: []Field{
			{"month", "date", "", "月份（該月 1 日）"},
			countyField,
			{"station_days", "number", "站日", "總站日數"},
			{"good_days", "number", "站日", "良好"},
			{"moderate_days", "number", "站日", "普通"},
			{"over100_pct", "number", "%", "AQI 大於 100 的站日比率"},
		},
		LatestSQL: `
			SELECT s.period, s.county_code, s.station_days::float8, s.good_days::float8, s.moderate_days::float8,
			       s.over100_pct::float8
			  FROM data.aqi_county_days s
			 WHERE ` + countyOnly + ` AND s.period_type = 'month'
			   AND s.period = (SELECT max(period) FROM data.aqi_county_days WHERE period_type = 'month')
			 ORDER BY s.county_code`,
		HistorySQL: history(`s.period, s.county_code, s.station_days::float8, s.good_days::float8, s.moderate_days::float8,
			       s.over100_pct::float8`, `data.aqi_county_days s`, countyOnly+` AND s.period_type = 'month'`,
			dayStart(`s.period`), `s.county_code::text`),
	},
	{
		ID:          "pollution_complaint",
		Description: "環境部的公害陳情案件數，各縣市每月一筆，依陳情事由分。latest 是最新一個月。",
		HasCounty:   true,
		Fields: []Field{
			{"month", "date", "", "月份（該月 1 日）"},
			countyField,
			{"total", "number", "件", "陳情總件數"},
			{"air", "number", "件", "空氣污染"},
			{"odor", "number", "件", "異味"},
			{"noise", "number", "件", "噪音"},
			{"water", "number", "件", "水污染"},
			{"waste", "number", "件", "廢棄物及環境衛生"},
		},
		LatestSQL: `
			SELECT s.period, s.county_code, s.total::float8, s.air::float8, s.odor::float8, s.noise::float8, s.water::float8,
			       s.waste::float8
			  FROM data.pollution_complaint s
			 WHERE ` + countyOnly + ` AND s.period_type = 'month'
			   AND s.period = (SELECT max(period) FROM data.pollution_complaint WHERE period_type = 'month')
			 ORDER BY s.county_code`,
		HistorySQL: history(`s.period, s.county_code, s.total::float8, s.air::float8, s.odor::float8, s.noise::float8, s.water::float8,
			       s.waste::float8`, `data.pollution_complaint s`, countyOnly+` AND s.period_type = 'month'`,
			dayStart(`s.period`), `s.county_code::text`),
	},
	{
		ID:          "crude_oil",
		Description: "能源署公布的國際原油價格（美元/桶），每個交易日、每種原油一筆：wti 西德州、dubai 杜拜、brent 布蘭特。latest 是最近一個交易日。",
		Fields: []Field{
			{"day", "date", "", "交易日"},
			{"benchmark", "string", "", "wti、dubai 或 brent"},
			{"usd_per_barrel", "number", "美元/桶", "價格"},
		},
		LatestSQL: `
			SELECT s.day, s.benchmark, s.usd_per_barrel::float8 FROM data.crude_oil_price s
			 WHERE ` + noFilter + ` AND s.day = (SELECT max(day) FROM data.crude_oil_price)
			 ORDER BY s.benchmark`,
		HistorySQL: history(`s.day, s.benchmark, s.usd_per_barrel::float8`, `data.crude_oil_price s`, noFilter,
			dayStart(`s.day`), `s.benchmark`),
	},
	{
		ID:          "energy_consumption",
		Description: "能源署的國內能源消費（千公升油當量），每月一筆，breakdown 為 sector 時依部門分，為 fuel 時依能源別分。latest 是最新一個月。",
		Fields: []Field{
			{"month", "date", "", "月份（該月 1 日）"},
			{"breakdown", "string", "", "sector 部門別或 fuel 能源別"},
			{"item", "string", "", "部門或能源名稱"},
			{"ktoe", "number", "千公升油當量", "消費量"},
		},
		LatestSQL: `
			SELECT s.month, s.breakdown, s.item, s.ktoe::float8 FROM data.energy_consumption_month s
			 WHERE ` + noFilter + ` AND s.month = (SELECT max(month) FROM data.energy_consumption_month)
			 ORDER BY s.breakdown, s.ktoe DESC`,
		HistorySQL: history(`s.month, s.breakdown, s.item, s.ktoe::float8`, `data.energy_consumption_month s`, noFilter,
			dayStart(`s.month`), `s.breakdown || s.item`),
	},
	{
		ID:          "renewable_county",
		Description: "台電的各縣市再生能源購入情形，每年、每個縣市、每種能源一筆。只含賣電給台電的案場。latest 是最新一年。",
		HasCounty:   true,
		Fields: []Field{
			yearField,
			countyField,
			{"source", "string", "", "solar 太陽光電、wind 風力、other 其他"},
			{"cases", "integer", "件", "案場數"},
			{"capacity_kw", "number", "瓩", "裝置容量"},
			{"purchased_kwh", "integer", "度", "購入電量"},
		},
		LatestSQL: `
			SELECT s.year::int, s.county_code, s.source, s.cases, s.capacity_kw::float8, s.purchased_kwh
			  FROM data.renewable_county s
			 WHERE ` + countyOnly + ` AND s.year = (SELECT max(year) FROM data.renewable_county)
			 ORDER BY s.county_code, s.source`,
		HistorySQL: history(`s.year::int, s.county_code, s.source, s.cases, s.capacity_kw::float8, s.purchased_kwh`,
			`data.renewable_county s`, countyOnly, yearEnd(`s.year`), `s.county_code::text || s.source`),
	},
	{
		ID:          "dependency",
		Description: "內政部統計處的扶養比、幼年與老年人口依賴比、老化指數，各縣市每月一筆。area 是縣市代碼，TW 為全國。latest 是最新一個月。",
		Fields: []Field{
			{"month", "date", "", "月份（該月 1 日）"},
			{"area", "string", "", "縣市代碼，TW 為全國"},
			{"dependency_ratio", "number", "%", "扶養比"},
			{"child_ratio", "number", "%", "幼年人口依賴比"},
			{"elderly_ratio", "number", "%", "老年人口依賴比"},
			{"aging_index", "number", "", "老化指數"},
		},
		LatestSQL: `
			SELECT s.month, s.area, s.dependency_ratio::float8, s.child_ratio::float8, s.elderly_ratio::float8,
			       s.aging_index::float8
			  FROM data.dependency_month s
			 WHERE ` + noFilter + ` AND s.month = (SELECT max(month) FROM data.dependency_month)
			 ORDER BY s.area`,
		HistorySQL: history(`s.month, s.area, s.dependency_ratio::float8, s.child_ratio::float8, s.elderly_ratio::float8,
			       s.aging_index::float8`, `data.dependency_month s`, noFilter, dayStart(`s.month`), `s.area`),
	},
	{
		ID:          "cdc_weekly",
		Description: "疾管署的流感併發重症、腸病毒併發重症、結核病新案，各縣市每週的確定病例數。week_start 是該週的星期日。latest 是最近 8 週。",
		HasCounty:   true,
		Fields: []Field{
			{"disease", "string", "", "flu_severe 流感併發重症、ev_severe 腸病毒併發重症、tb 結核病"},
			{"year", "integer", "", "年"},
			{"week", "integer", "", "週別"},
			{"week_start", "date", "", "該週的星期日"},
			countyField,
			{"cases", "integer", "例", "確定病例數"},
		},
		LatestSQL: `
			SELECT s.disease, s.year::int, s.week::int, s.week_start, s.county_code, s.cases FROM data.cdc_weekly_county s
			 WHERE ` + countyOnly + ` AND s.week_start > (SELECT max(week_start) FROM data.cdc_weekly_county) - 56
			 ORDER BY s.week_start DESC, s.disease, s.county_code`,
		HistorySQL: history(`s.disease, s.year::int, s.week::int, s.week_start, s.county_code, s.cases`, `data.cdc_weekly_county s`,
			countyOnly, dayStart(`s.week_start`), `s.disease || s.county_code`),
	},
	{
		ID:          "drug_recall",
		Description: "食藥署公布的回收藥品，每一次回收一筆，含分級、品名、許可證、批號與原因。latest 是最近 100 筆。",
		Fields: []Field{
			{"recalled_on", "date", "", "公告日期"},
			{"grade", "string", "", "回收分級"},
			{"product", "string", "", "品名"},
			{"license_no", "string", "", "許可證字號"},
			{"batch", "string", "", "批號"},
			{"holder", "string", "", "許可證持有者"},
			{"reason", "string", "", "回收原因"},
		},
		LatestSQL: `
			SELECT s.recalled_on, s.grade, s.product, s.license_no, s.batch, s.holder, s.reason FROM data.drug_recall s
			 WHERE ` + noFilter + `
			 ORDER BY s.recalled_on DESC, s.recall_id LIMIT 100`,
		HistorySQL: history(`s.recalled_on, s.grade, s.product, s.license_no, s.batch, s.holder, s.reason`, `data.drug_recall s`,
			noFilter, dayStart(`s.recalled_on`), `s.recall_id`),
	},
	{
		ID:          "cpi",
		Description: "主計總處的消費者物價基本分類指數，2015 年起每月、每個分類一筆，含葉菜、電費這類小類。level 1 是總指數。idx 以民國 110 年為 100，yoy 是年增率。latest 是最新一個月。",
		Fields: []Field{
			{"month", "date", "", "月份（該月 1 日）"},
			{"item", "string", "", "分類名稱"},
			{"level", "integer", "", "分類層級，1 是總指數"},
			{"parent", "string", "", "上一層分類"},
			{"idx", "number", "", "指數"},
			{"yoy", "number", "%", "年增率"},
		},
		LatestSQL: `
			SELECT s.month, s.item, s.level::int, s.parent, s.idx::float8, s.yoy::float8 FROM data.cpi_item s
			 WHERE ` + noFilter + ` AND s.month = (SELECT max(month) FROM data.cpi_item)
			 ORDER BY s.sort`,
		HistorySQL: history(`s.month, s.item, s.level::int, s.parent, s.idx::float8, s.yoy::float8`, `data.cpi_item s`, noFilter,
			dayStart(`s.month`), `s.item`),
	},
	{
		ID:          "business_count",
		Description: "財政部的各縣市營利事業家數，每年、每個縣市一筆。latest 是最新一年。",
		HasCounty:   true,
		Fields: []Field{
			yearField,
			countyField,
			{"count", "number", "家", "營利事業家數"},
		},
		LatestSQL: `
			SELECT s.year::int, s.county_code, s.count::float8 FROM data.business_count s
			 WHERE ` + countyOnly + ` AND s.year = (SELECT max(year) FROM data.business_count)
			 ORDER BY s.county_code`,
		HistorySQL: history(`s.year::int, s.county_code, s.count::float8`, `data.business_count s`, countyOnly,
			yearEnd(`s.year`), `s.county_code`),
	},
	{
		ID:          "labor_violation",
		Description: "勞動部公布的違反勞動基準法、性別平等工作法、職業安全衛生法事業單位，最近三年。只有事業單位名稱，不含負責人姓名。latest 是最近 500 筆。",
		HasCounty:   true,
		Fields: []Field{
			{"law", "string", "", "法規"},
			{"authority", "string", "", "主管機關"},
			countyField,
			{"published_on", "date", "", "公告日期"},
			{"decided_on", "date", "", "處分日期"},
			{"doc_no", "string", "", "處分字號"},
			{"unit_name", "string", "", "事業單位名稱，個人雇主為空值"},
			{"law_articles", "string", "", "違反的法規條文"},
			{"content", "string", "", "違反內容"},
			{"fine", "number", "元", "罰鍰金額"},
		},
		LatestSQL: `
			SELECT s.law, s.authority, s.county_code, s.published_on, s.decided_on, s.doc_no, s.unit_name, s.law_articles,
			       s.content, s.fine::float8
			  FROM data.labor_violation s
			 WHERE ` + countyOnly + `
			 ORDER BY s.published_on DESC, s.doc_no LIMIT 500`,
		HistorySQL: history(`s.law, s.authority, s.county_code, s.published_on, s.decided_on, s.doc_no, s.unit_name, s.law_articles,
			       s.content, s.fine::float8`, `data.labor_violation s`, countyOnly, dayStart(`s.published_on`), `s.doc_no`),
	},
	{
		ID:          "vehicle_county",
		Description: "國發會整理的各縣市汽車數與機車數，每年年底一筆。area 是縣市代碼，TW 為臺閩地區。latest 是最新一年。",
		Fields: []Field{
			yearField,
			{"area", "string", "", "縣市代碼，TW 為臺閩地區"},
			{"cars", "integer", "輛", "汽車數"},
			{"passenger_cars", "integer", "輛", "自用小客車"},
			{"buses_trucks", "integer", "輛", "大客車與貨車"},
			{"motorcycles", "integer", "輛", "機車數"},
		},
		LatestSQL: `
			SELECT s.year::int, s.area, s.cars, s.passenger_cars, s.buses_trucks, s.motorcycles FROM data.vehicle_county s
			 WHERE ` + noFilter + ` AND s.year = (SELECT max(year) FROM data.vehicle_county)
			 ORDER BY s.area`,
	},
	{
		ID:          "tourism_spot_visitors",
		Description: "觀光署的主要觀光遊憩據點遊客人次，每個據點每月一筆。latest 是最新一年。",
		HasCounty:   true,
		LatestPaged: true,
		Fields: []Field{
			yearField,
			{"month", "integer", "", "月"},
			countyField,
			{"spot", "string", "", "遊憩據點"},
			{"category", "string", "", "據點類型"},
			{"visitors", "number", "人次", "遊客人次"},
		},
		LatestSQL: listLatest(`s.year::int, s.month::int, s.county_code, s.spot, s.category, s.visitors::float8`,
			`data.tourism_spot_visitors s`,
			countyOnly+` AND s.year = (SELECT max(year) FROM data.tourism_spot_visitors)`,
			`lpad(s.month::text, 2, '0') || s.area || s.spot`),
	},
}
