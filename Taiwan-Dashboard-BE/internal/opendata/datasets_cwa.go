// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package opendata

// 氣象署進階會員後加入的資料集：鄉鎮預報、潮汐、日出日沒、海嘯
var cwaDatasets = []Dataset{
	{
		ID: "town_forecast",
		Description: "中央氣象署的鄉鎮未來 3 天天氣預報，368 個鄉鎮市區，每 3 小時一個時段。latest 是還沒結束的時段（分頁）。" +
			"同一個時段之後發布的預報會覆寫前面的，結束兩天後刪除，所以沒有歷史資料。鄉鎮清單在 sites。本站每小時更新一次。",
		HasCounty: true, HasSite: true, LatestPaged: true,
		SiteFields: townSiteFields,
		SitesSQL:   townSitesSQL,
		LatestFields: []Field{
			{"geocode", "string", "", "鄉鎮代碼"},
			{"starts_at", "timestamp", "", "時段開始"},
			{"ends_at", "timestamp", "", "時段結束"},
			{"weather", "string", "", "天氣現象，例如多雲時晴"},
			{"weather_code", "integer", "", "氣象署的天氣現象代碼"},
			{"rain_chance_pct", "integer", "%", "3 小時降雨機率"},
			{"temp_c", "integer", "°C", "時段開始的溫度"},
			{"apparent_c", "integer", "°C", "時段開始的體感溫度"},
			{"humidity_pct", "integer", "%", "相對濕度"},
			{"wind_ms", "integer", "公尺/秒", "風速"},
			{"beaufort", "integer", "級", "蒲福風級"},
			{"wind_dir", "string", "", "風向，例如偏北風"},
			{"comfort", "string", "", "舒適度，例如稍有寒意"},
		},
		LatestSQL: listLatest(`f.geocode, f.starts_at, f.ends_at, f.weather, f.weather_code, f.rain_chance_pct, f.temp_c,
			f.apparent_c, f.humidity_pct, f.wind_ms, f.beaufort, f.wind_dir, f.comfort`,
			`data.town_forecast f JOIN ref.forecast_town s USING (geocode)`,
			countyCond+` AND ($2::text IS NULL OR f.geocode = $2) AND f.ends_at > now()`, townPeriodKey),
	},
	{
		ID: "town_forecast_week",
		Description: "中央氣象署的鄉鎮未來 1 週天氣預報，每 12 小時一個時段，含紫外線指數（只有白天時段）。latest 是還沒結束的時段（分頁）。" +
			"結束兩天後刪除，所以沒有歷史資料。鄉鎮清單在 sites。本站每 3 小時更新一次。",
		HasCounty: true, HasSite: true, LatestPaged: true,
		SiteFields: townSiteFields,
		SitesSQL:   townSitesSQL,
		LatestFields: []Field{
			{"geocode", "string", "", "鄉鎮代碼"},
			{"starts_at", "timestamp", "", "時段開始"},
			{"ends_at", "timestamp", "", "時段結束"},
			{"weather", "string", "", "天氣現象"},
			{"weather_code", "integer", "", "氣象署的天氣現象代碼"},
			{"rain_chance_pct", "integer", "%", "12 小時降雨機率，部分時段沒有"},
			{"max_temp_c", "integer", "°C", "最高溫"},
			{"min_temp_c", "integer", "°C", "最低溫"},
			{"max_apparent_c", "integer", "°C", "最高體感溫度"},
			{"min_apparent_c", "integer", "°C", "最低體感溫度"},
			{"humidity_pct", "integer", "%", "平均相對濕度"},
			{"uvi", "integer", "", "紫外線指數，只有白天時段"},
			{"uv_level", "string", "", "紫外線等級，例如中量級"},
			{"wind_ms", "integer", "公尺/秒", "風速"},
			{"beaufort", "integer", "級", "蒲福風級"},
			{"wind_dir", "string", "", "風向"},
			{"description", "string", "", "天氣預報綜合描述"},
		},
		LatestSQL: listLatest(`f.geocode, f.starts_at, f.ends_at, f.weather, f.weather_code, f.rain_chance_pct, f.max_temp_c,
			f.min_temp_c, f.max_apparent_c, f.min_apparent_c, f.humidity_pct, f.uvi, f.uv_level, f.wind_ms, f.beaufort,
			f.wind_dir, f.description`,
			`data.town_forecast_week f JOIN ref.forecast_town s USING (geocode)`,
			countyCond+` AND ($2::text IS NULL OR f.geocode = $2) AND f.ends_at > now()`, townPeriodKey),
	},
	{
		ID: "tide_forecast",
		Description: "中央氣象署的潮汐預報，涵蓋沿海鄉鎮、漁港、海水浴場和潛點，未來約一個月每次滿潮與乾潮的時間和潮高。" +
			"latest 是還沒發生的潮汐（分頁）。兩天以前的資料會刪除，所以沒有歷史資料。地點清單在 sites。本站每天更新一次。",
		HasCounty: true, HasSite: true, LatestPaged: true,
		SiteFields: []Field{
			{"station_id", "string", "", "地點代碼"},
			{"name", "string", "", "地點名稱"},
			countyField,
			lonField, latField,
		},
		SitesSQL: `
			SELECT s.station_id, s.name, s.county_code, ` + lonLat + `
			  FROM ref.tide_station s WHERE ` + countyCond + ` ORDER BY s.station_id`,
		LatestFields: []Field{
			{"station_id", "string", "", "地點代碼"},
			{"at", "timestamp", "", "滿潮或乾潮的時間"},
			{"tide", "string", "", "滿潮或乾潮"},
			{"height_cm", "integer", "公分", "潮高（相對當地平均海平面）"},
			{"tide_range", "string", "", "當天潮差：大、中、小"},
			{"lunar_date", "string", "", "農曆日期"},
		},
		LatestSQL: listLatest(`f.station_id, f.at, f.tide, f.height_cm, f.tide_range, f.lunar_date`,
			`data.tide_forecast f JOIN ref.tide_station s USING (station_id)`,
			countyCond+` AND ($2::text IS NULL OR f.station_id = $2) AND f.at > now()`,
			`f.station_id || to_char(f.at AT TIME ZONE 'Asia/Taipei', 'YYYYMMDDHH24MI')`),
	},
	{
		ID:          "sun_moon",
		Description: "中央氣象署各縣市每天的日出、日沒、月出、月沒時刻與方位（臺灣時間）。latest 是今天起的 30 天。歷史資料依日期查詢。",
		HasCounty:   true,
		Fields: []Field{
			countyField,
			{"date", "date", "", "日期"},
			{"civil_dawn", "string", "", "民用曙光始，例如 06:16"},
			{"sunrise", "string", "", "日出"},
			{"sunrise_az", "integer", "度", "日出方位角"},
			{"sun_transit", "string", "", "太陽過中天"},
			{"sun_transit_alt", "string", "", "過中天仰角，例如 44S"},
			{"sunset", "string", "", "日沒"},
			{"sunset_az", "integer", "度", "日沒方位角"},
			{"civil_dusk", "string", "", "民用暮光終"},
			{"moonrise", "string", "", "月出，當天沒有月出時為空值"},
			{"moonrise_az", "integer", "度", "月出方位角"},
			{"moon_transit", "string", "", "月球過中天"},
			{"moon_transit_alt", "string", "", "月球過中天仰角"},
			{"moonset", "string", "", "月沒，當天沒有月沒時為空值"},
			{"moonset_az", "integer", "度", "月沒方位角"},
		},
		LatestSQL: `
			SELECT ` + sunMoonCols + ` FROM data.sun_moon s
			 WHERE ` + countyOnly + ` AND s.date >= (now() AT TIME ZONE 'Asia/Taipei')::date
			 ORDER BY s.date, s.county_code`,
		HistorySQL: history(sunMoonCols, `data.sun_moon s`, countyOnly, dayStart(`s.date`), `s.county_code::text`),
		Months:     `SELECT to_char(date, 'YYYY-MM'), count(*) FROM data.sun_moon GROUP BY 1 ORDER BY 1`,
	},
	{
		ID:          "tsunami",
		Description: "中央氣象署的海嘯消息與海嘯警報，每一報一列。多數是國外大地震的通報。latest 是近一年的資料。歷史資料依發布時間查詢。",
		Fields: []Field{
			{"tsunami_no", "integer", "", "海嘯編號"},
			{"report_seq", "integer", "", "第幾報"},
			{"issued_at", "timestamp", "", "發布時間"},
			{"valid_until", "timestamp", "", "有效時間"},
			{"report_type", "string", "", "海嘯消息或海嘯警報"},
			{"report_color", "string", "", "綠色、黃色、橘色、紅色"},
			{"content", "string", "", "內容"},
			{"report_url", "string", "", "氣象署的報告網址"},
			{"origin_time", "timestamp", "", "地震發生時間"},
			{"source", "string", "", "通報單位"},
			{"location", "string", "", "震央位置"},
			lonField, latField,
			{"magnitude", "number", "", "地震規模"},
			{"depth_km", "number", "公里", "震源深度"},
		},
		LatestSQL: `
			SELECT ` + tsunamiCols + ` FROM data.tsunami s
			 WHERE ` + noFilter + ` AND s.issued_at >= now() - interval '1 year'
			 ORDER BY s.issued_at DESC`,
		HistorySQL: history(tsunamiCols, `data.tsunami s`, noFilter, `s.issued_at`,
			`lpad(s.tsunami_no::text, 10, '0') || lpad(s.report_seq::text, 3, '0')`),
		Months: months(`issued_at`, `data.tsunami`),
	},
	{
		ID: "weather_advisory",
		Description: "中央氣象署的低溫特報、高溫資訊與濃霧特報（這三種不在 weather_warning 裡）。每次發布一列，影響地區合併成一個欄位。" +
			"latest 是近 30 天發布的。歷史資料依生效時間查詢。",
		Fields: []Field{
			{"event", "string", "", "低溫、高溫或濃霧"},
			{"effective", "timestamp", "", "生效時間"},
			{"onset", "timestamp", "", "開始時間"},
			{"expires", "timestamp", "", "結束時間"},
			{"headline", "string", "", "標題，例如低溫特報"},
			{"level", "string", "", "燈號，例如低溫黃色燈號"},
			{"color", "string", "", "燈號顏色：黃色、橙色、紅色"},
			{"description", "string", "", "說明"},
			{"instruction", "string", "", "建議的防範措施"},
			{"web", "string", "", "氣象署網頁"},
			{"areas", "string", "", "影響地區，以頓號分隔，例如新北市平溪區、彰化縣"},
		},
		LatestSQL: `
			SELECT ` + advisoryCols + ` FROM data.weather_advisory s
			 WHERE ` + noFilter + ` AND s.effective >= now() - interval '30 days'
			 ORDER BY s.effective DESC`,
		HistorySQL: history(advisoryCols, `data.weather_advisory s`, noFilter, `s.effective`, `s.event`),
		Months:     months(`effective`, `data.weather_advisory`),
	},
	{
		ID: "health_weather",
		Description: "中央氣象署的健康氣象，各鄉鎮未來 5 天的熱傷害指數（逐 3 小時）、冷傷害指數與溫差提醒（逐日）。" +
			"latest 是還沒結束的時段（分頁），可以用 site 指定鄉鎮。結束兩天後刪除，所以沒有歷史資料。鄉鎮清單在 sites。本站每 3 小時更新一次。",
		HasCounty: true, HasSite: true, LatestPaged: true,
		SiteFields: townSiteFields,
		SitesSQL:   townSitesSQL,
		LatestFields: []Field{
			{"geocode", "string", "", "鄉鎮代碼"},
			{"kind", "string", "", "heat（熱傷害）、cold（冷傷害）、temp_diff（溫差提醒）"},
			{"starts_at", "timestamp", "", "時段開始"},
			{"ends_at", "timestamp", "", "時段結束"},
			{"index_value", "integer", "", "熱傷害指數或冷傷害指數，溫差提醒沒有"},
			{"max_temp_c", "integer", "°C", "溫差提醒的最高溫"},
			{"min_temp_c", "integer", "°C", "溫差提醒的最低溫"},
			{"warning", "string", "", "提醒等級：注意、警戒、危險、高危險，沒有提醒時為空值"},
		},
		LatestSQL: listLatest(`h.geocode, h.kind, h.starts_at, h.ends_at, h.index_value, h.max_temp_c, h.min_temp_c, h.warning`,
			`data.town_health h JOIN ref.forecast_town s USING (geocode)`,
			countyCond+` AND ($2::text IS NULL OR h.geocode = $2) AND h.ends_at > now()`,
			`h.geocode || h.kind || to_char(h.starts_at AT TIME ZONE 'Asia/Taipei', 'YYYYMMDDHH24')`),
	},
	{
		ID: "climate",
		Description: "中央氣象署有人氣象站今年的每日雨量（約晚兩天公布）。微量雨記為 0。latest 是最近 30 天。歷史資料依日期查詢。" +
			"各站各月的平年值在 sites。",
		HasSite: true,
		SiteFields: []Field{
			{"station_id", "string", "", "測站代碼"},
			{"station_name", "string", "", "測站名稱"},
			{"month", "integer", "", "月份"},
			{"temp_mean_c", "number", "°C", "平均氣溫的平年值"},
			{"temp_max_c", "number", "°C", "平均最高溫"},
			{"temp_min_c", "number", "°C", "平均最低溫"},
			{"rain_mm", "number", "毫米", "月雨量的平年值"},
			{"rain_days", "number", "天", "雨量 0.1 毫米以上的日數"},
			{"start_year", "integer", "", "統計起始年"},
			{"end_year", "integer", "", "統計結束年"},
		},
		SitesSQL: `
			SELECT s.station_id, s.station_name, s.month, s.temp_mean_c::float8, s.temp_max_c::float8,
			       s.temp_min_c::float8, s.rain_mm::float8, s.rain_days::float8, s.start_year, s.end_year
			  FROM data.climate_normal s WHERE $1::text IS NULL ORDER BY s.station_id, s.month`,
		Fields: []Field{
			{"station_id", "string", "", "測站代碼"},
			{"station_name", "string", "", "測站名稱"},
			{"date", "date", "", "日期"},
			{"rain_mm", "number", "毫米", "日雨量，缺測時為空值"},
		},
		LatestSQL: `
			SELECT s.station_id, s.station_name, s.date, s.rain_mm::float8 FROM data.rain_daily s
			 WHERE $1::text IS NULL AND ($2::text IS NULL OR s.station_id = $2)
			   AND s.date >= (SELECT max(date) FROM data.rain_daily) - 30
			 ORDER BY s.date, s.station_id`,
		HistorySQL: history(`s.station_id, s.station_name, s.date, s.rain_mm::float8`, `data.rain_daily s`,
			`$1::text IS NULL AND ($2::text IS NULL OR s.station_id = $2)`, dayStart(`s.date`), `s.station_id`),
		Months: `SELECT to_char(date, 'YYYY-MM'), count(*) FROM data.rain_daily GROUP BY 1 ORDER BY 1`,
	},
	{
		ID: "marine_obs",
		Description: "中央氣象署浮標站與潮位站的海況監測，含潮高、浪高、浪向、週期、海溫、氣溫、氣壓與風。latest 是每站最近一筆；" +
			"history 只保留最近兩天。測站座標來自氣象署網站的測站清單。",
		HasCounty: true, HasSite: true,
		SiteFields: []Field{
			{"station_id", "string", "", "測站代碼"},
			{"name", "string", "", "測站名稱"},
			{"area", "string", "", "所在海域"},
			countyField,
			lonField, latField,
		},
		SitesSQL: `
			SELECT s.station_id, s.name, s.area, s.county_code, ` + lonLat + `
			  FROM ref.marine_station s WHERE ` + countyCond + ` ORDER BY s.station_id`,
		Fields: []Field{
			{"station_id", "string", "", "測站代碼"},
			{"observed_at", "timestamp", "", "觀測時間"},
			{"tide_height_m", "number", "公尺", "潮高"},
			{"tide_level", "string", "", "漲潮或退潮"},
			{"wave_height_m", "number", "公尺", "浪高"},
			{"wave_dir", "string", "", "浪向"},
			{"wave_period_s", "number", "秒", "波浪週期"},
			{"sea_temp_c", "number", "°C", "海溫"},
			{"air_temp_c", "number", "°C", "氣溫"},
			{"pressure_hpa", "number", "百帕", "氣壓"},
			{"wind_ms", "number", "公尺/秒", "風速"},
			{"wind_dir", "string", "", "風向"},
		},
		LatestSQL: `
			SELECT DISTINCT ON (o.station_id) ` + marineCols + `
			  FROM data.marine_obs o LEFT JOIN ref.marine_station s USING (station_id)
			 WHERE ($1::text IS NULL OR s.county_code = $1) AND ($2::text IS NULL OR o.station_id = $2)
			 ORDER BY o.station_id, o.observed_at DESC`,
		HistorySQL: history(marineCols, `data.marine_obs o LEFT JOIN ref.marine_station s USING (station_id)`,
			`($1::text IS NULL OR s.county_code = $1) AND ($2::text IS NULL OR o.station_id = $2)`, `o.observed_at`, `o.station_id`),
		Months: months(`observed_at`, `data.marine_obs`),
	},
	{
		ID:          "foreign_resident",
		Description: "內政部統計處的各縣市外僑居留人數，依國籍分（年底人數，每年一筆）。nationality 為「總計」時是全部國籍。",
		HasCounty:   true,
		Fields: []Field{
			{"year", "integer", "", "年（西元）"},
			countyField,
			{"nationality", "string", "", "國籍，例如越南、印尼；總計為全部"},
			{"residents", "integer", "人", "外僑居留人數"},
		},
		LatestSQL: `
			SELECT s.year, s.county_code, s.nationality, s.residents FROM data.foreign_resident s
			 WHERE ` + countyOnly + ` AND s.year = (SELECT max(year) FROM data.foreign_resident)
			 ORDER BY s.county_code, s.residents DESC`,
		HistorySQL: history(`s.year, s.county_code, s.nationality, s.residents`, `data.foreign_resident s`, countyOnly,
			yearEnd(`s.year`), `s.county_code::text || s.nationality`),
		Months: `SELECT year || '-12', count(*) FROM data.foreign_resident GROUP BY year ORDER BY 1`,
	},
	{
		ID:          "school_students",
		Description: "教育部統計處各級學校校別資料彙總的各縣市國小、國中、高中職班級數、學生數與專任教師數（每學年）。高中職沒有教師數。",
		HasCounty:   true,
		Fields: []Field{
			{"school_year", "integer", "", "學年度（民國）"},
			countyField,
			{"level", "string", "", "elementary（國小）、junior（國中）、senior（高中職）"},
			{"classes", "integer", "班", "班級數"},
			{"students", "integer", "人", "學生數"},
			{"teachers", "integer", "人", "專任教師數"},
		},
		LatestSQL: `
			SELECT s.school_year, s.county_code, s.level, s.classes, s.students, s.teachers FROM data.school_students s
			 WHERE ` + countyOnly + ` AND s.school_year = (SELECT max(school_year) FROM data.school_students)
			 ORDER BY s.county_code, s.level`,
		HistorySQL: history(`s.school_year, s.county_code, s.level, s.classes, s.students, s.teachers`, `data.school_students s`,
			countyOnly, `make_timestamptz(s.school_year + 1911, 8, 1, 0, 0, 0, 'Asia/Taipei')`, `s.county_code::text || s.level`),
		Months: `SELECT (school_year + 1911) || '-08', count(*) FROM data.school_students GROUP BY school_year ORDER BY 1`,
	},
	{
		ID:          "crime_month",
		Description: "內政部統計處的各縣市警察局每月受（處）理刑事案件發生件數，依案類分。category 為「總計」時是全部案類。latest 是最新一個月。",
		HasCounty:   true,
		Fields: []Field{
			{"month", "date", "", "月份（該月 1 日）"},
			countyField,
			{"category", "string", "", "案類，例如竊盜、詐欺背信；總計為全部"},
			{"cases", "integer", "件", "發生件數"},
		},
		LatestSQL: `
			SELECT s.month, s.county_code, s.category, s.cases FROM data.crime_month s
			 WHERE ` + countyOnly + ` AND s.month = (SELECT max(month) FROM data.crime_month)
			 ORDER BY s.county_code, s.cases DESC`,
		HistorySQL: history(`s.month, s.county_code, s.category, s.cases`, `data.crime_month s`, countyOnly,
			dayStart(`s.month`), `s.county_code::text || s.category`),
		Months: `SELECT to_char(month, 'YYYY-MM'), count(*) FROM data.crime_month GROUP BY 1 ORDER BY 1`,
	},
	{
		ID:          "er_crowding",
		Description: "健保署的急診轉住院暫留急診超過 48 小時案件比率（%），每季、每家醫院一筆，是衡量急診壅塞的指標。latest 是最新一季。",
		HasCounty:   true,
		Fields: []Field{
			{"quarter", "string", "", "年度季別，例如 2026Q2"},
			{"hosp_id", "string", "", "醫事機構代碼"},
			{"hosp_name", "string", "", "醫院名稱"},
			countyField,
			{"ratio_pct", "number", "%", "該院的比率"},
			{"national_pct", "number", "%", "全國的比率"},
		},
		LatestSQL: `
			SELECT s.quarter, s.hosp_id, s.hosp_name, s.county_code, s.ratio_pct::float8, s.national_pct::float8
			  FROM data.er_crowding s
			 WHERE ` + countyOnly + ` AND s.quarter = (SELECT max(quarter) FROM data.er_crowding)
			 ORDER BY s.ratio_pct DESC NULLS LAST, s.hosp_id`,
	},
	{
		ID:          "nhi_indicator",
		Description: "健保署的醫療品質指標（%），每季、每家院所一筆，保留最近兩年。indicator：triage1_8h、triage2_8h、triage3_8h（檢傷一到三級急診病人 8 小時內轉入病房比率）、hospice（安寧緩和醫療意願比率）、antibiotic（基層診所抗生素使用率）、checkup_40_64、checkup_65、checkup_u3、checkup_3_6（健康檢查普及率）。latest 是各指標最新一季。",
		HasCounty:   true,
		Fields: []Field{
			{"indicator", "string", "", "指標代碼"},
			{"quarter", "string", "", "年度季別，例如 2026Q2"},
			{"hosp_id", "string", "", "醫事機構代碼"},
			{"hosp_name", "string", "", "院所名稱"},
			countyField,
			{"value_pct", "number", "%", "該院所的指標值"},
		},
		LatestSQL: `
			SELECT s.indicator, s.quarter, s.hosp_id, s.hosp_name, s.county_code, s.value_pct::float8
			  FROM data.nhi_indicator s
			 WHERE ` + countyOnly + ` AND s.quarter = (SELECT max(quarter) FROM data.nhi_indicator m WHERE m.indicator = s.indicator)
			 ORDER BY s.indicator, s.value_pct DESC NULLS LAST, s.hosp_id`,
	},
	{
		ID:          "imaging_device",
		Description: "各醫院的電腦斷層（CT）與磁振造影（MRI）設備：廠牌、型號、CT 切數或 MRI 磁場強度、機齡。",
		HasCounty:   true,
		Fields: []Field{
			{"kind", "string", "", "CT 或 MRI"},
			{"hosp_id", "string", "", "醫事機構代碼"},
			{"hosp_name", "string", "", "醫院名稱"},
			countyField,
			{"brand", "string", "", "廠牌"},
			{"model", "string", "", "型號"},
			{"spec", "number", "", "CT 切數或 MRI 磁場強度（T）"},
			{"age_years", "integer", "年", "機齡"},
		},
		LatestSQL: `
			SELECT s.kind, s.hosp_id, s.hosp_name, s.county_code, s.brand, s.model, s.spec::float8, s.age_years
			  FROM data.imaging_device s
			 WHERE ` + countyOnly + `
			 ORDER BY s.kind, s.county_code, s.hosp_id`,
	},
	{
		ID:          "self_pay_item",
		Description: "健保自付差額特材（特殊人工水晶體、塗藥支架、人工髖關節等）各院所向民眾收取的差額，含健保給付點數。",
		HasCounty:   true,
		Fields: []Field{
			{"hosp_id", "string", "", "醫事機構代碼"},
			{"hosp_name", "string", "", "院所名稱"},
			countyField,
			{"category", "string", "", "自付差額品項類別"},
			{"func_class", "string", "", "功能分類"},
			{"item_code", "string", "", "品項代碼"},
			{"name", "string", "", "品項中文名稱"},
			{"nhi_points", "number", "點", "健保給付點數"},
			{"price", "number", "元", "院所收費（民眾自付差額）"},
		},
		LatestSQL: `
			SELECT s.hosp_id, s.hosp_name, s.county_code, s.category, s.func_class, s.item_code, s.name,
			       s.nhi_points::float8, s.price::float8
			  FROM data.self_pay_item s
			 WHERE ` + countyOnly + `
			 ORDER BY s.category, s.item_code, s.price`,
	},
	{
		ID:          "home_care",
		Description: "參加健保居家醫療整合照護計畫的院所與所屬照護團隊（只列目前有效的）。",
		HasCounty:   true,
		Fields: []Field{
			{"hosp_id", "string", "", "醫事機構代碼"},
			{"hosp_name", "string", "", "院所名稱"},
			countyField,
			{"team_code", "string", "", "整合團隊代碼"},
			{"team_name", "string", "", "整合團隊名稱"},
			{"lead", "boolean", "", "是否為主責機構"},
		},
		LatestSQL: `
			SELECT s.hosp_id, s.hosp_name, s.county_code, s.team_code, s.team_name, s.lead
			  FROM data.home_care s
			 WHERE ` + countyOnly + `
			 ORDER BY s.team_code, s.hosp_id`,
	},
	{
		ID:          "drug_claim",
		Description: "健保藥品申報的醫令量，依藥品分類分組（成分、劑型、含量）加總，每年一筆。最新年度可能不滿 12 個月，months 是該年包含的月數。",
		Fields: []Field{
			{"year", "integer", "", "西元年"},
			{"name", "string", "", "藥品分類分組名稱"},
			{"qty", "number", "", "醫令量"},
			{"months", "integer", "月", "該年包含的月數"},
		},
		LatestSQL: `
			SELECT s.year, s.name, s.qty::float8, s.months
			  FROM data.drug_claim s
			 WHERE s.year = (SELECT max(year) FROM data.drug_claim)
			 ORDER BY s.qty DESC, s.name`,
	},
	{
		ID:          "unemp_county",
		Description: "主計總處人力資源調查的各縣市失業率（%），有年資料（2025）與半年資料（2026H1）。area 是縣市代碼，TW 是臺灣地區。latest 是最新一期。",
		Fields: []Field{
			{"period", "string", "", "期別：2025 或 2026H1、2025H2"},
			{"area", "string", "", "縣市代碼，TW 為臺灣地區"},
			{"rate", "number", "%", "失業率"},
		},
		LatestSQL: `
			SELECT s.period, s.area, s.rate::float8 FROM data.unemp_county s
			 WHERE s.period = (SELECT max(period) FROM data.unemp_county) ORDER BY s.area`,
	},
	{
		ID:          "wage_month",
		Description: "受僱員工每人每月總薪資（元），含工業及服務業、男女與各行業。latest 是最新月份。",
		Fields: []Field{
			{"month", "date", "", "月份（該月 1 日）"},
			{"industry", "string", "", "行業或類別"},
			{"wage", "number", "元", "每人每月總薪資"},
		},
		LatestSQL: `
			SELECT s.month, s.industry, s.wage::float8 FROM data.wage_month s
			 WHERE s.month = (SELECT max(month) FROM data.wage_month) ORDER BY s.industry`,
	},
	{
		ID:          "occ_injury",
		Description: "勞動部重大職業災害，每件一筆，保留最近三個年度。latest 是最近 90 天。",
		HasCounty:   true,
		Fields: []Field{
			{"date", "date", "", "發生日期"},
			{"company", "string", "", "事業單位"},
			{"industry", "string", "", "行業別"},
			{"disaster_type", "string", "", "災害類型"},
			{"victims", "integer", "人", "罹災人數"},
			countyField,
		},
		LatestSQL: `
			SELECT s.date, s.company, s.industry, s.disaster_type, s.victims, s.county_code FROM data.occ_injury s
			 WHERE ` + countyOnly + ` AND s.date >= (SELECT max(date) - 90 FROM data.occ_injury)
			 ORDER BY s.date DESC, s.company`,
	},
	{
		ID:          "tax_revenue",
		Description: "財政部全國賦稅收入實徵淨額（千元），每月按稅目。latest 是最新月份。各縣市年資料見網站的財政稅收頁。",
		Fields: []Field{
			{"month", "date", "", "月份（該月 1 日）"},
			{"tax", "string", "", "稅目，總計為全部稅收"},
			{"amount", "number", "千元", "實徵淨額"},
		},
		LatestSQL: `
			SELECT s.month, s.tax, s.amount::float8 FROM data.tax_month s
			 WHERE s.month = (SELECT max(month) FROM data.tax_month) ORDER BY s.amount DESC`,
	},
	{
		ID:          "aed",
		Description: "衛福部登錄的 AED 設置地點，每台一筆。",
		HasCounty:   true,
		Fields: []Field{
			{"aed_id", "string", "", "AED 編號"},
			{"place", "string", "", "場所名稱"},
			countyField,
			{"town", "string", "", "鄉鎮市區"},
			{"address", "string", "", "地址"},
			{"category", "string", "", "場所分類"},
			{"spot", "string", "", "放置地點"},
			{"lat", "number", "", "緯度"},
			{"lng", "number", "", "經度"},
		},
		LatestSQL: `
			SELECT s.aed_id, s.place, s.county_code, s.town, s.address, s.category, s.spot, s.lat::float8, s.lng::float8
			  FROM data.aed s WHERE ` + countyOnly + ` ORDER BY s.county_code, s.aed_id`,
	},
	{
		ID:          "public_toilet",
		Description: "環境部全國公廁建檔資料，每間廁所一筆，含類型（男廁、女廁、無障礙、親子等）、評等與是否有尿布台。",
		HasCounty:   true,
		Fields: []Field{
			{"number", "string", "", "公廁編號"},
			{"name", "string", "", "名稱"},
			countyField,
			{"type", "string", "", "廁所類型"},
			{"place_type", "string", "", "場所類型"},
			{"grade", "string", "", "評等"},
			{"diaper", "boolean", "", "是否有尿布台"},
			{"lat", "number", "", "緯度"},
			{"lng", "number", "", "經度"},
		},
		LatestSQL: `
			SELECT s.number, s.name, s.county_code, s.type, s.place_type, s.grade, s.diaper, s.lat::float8, s.lng::float8
			  FROM data.public_toilet s WHERE ` + countyOnly + ` ORDER BY s.county_code, s.number`,
	},
	{
		ID:          "library",
		Description: "全國公共圖書館（含分館）的名稱、地址與座標。",
		HasCounty:   true,
		Fields: []Field{
			{"name", "string", "", "圖書館名稱"},
			countyField,
			{"town", "string", "", "鄉鎮市區"},
			{"address", "string", "", "地址"},
			{"lat", "number", "", "緯度"},
			{"lng", "number", "", "經度"},
		},
		LatestSQL: `
			SELECT s.name, s.county_code, s.town, s.address, s.lat::float8, s.lng::float8
			  FROM data.library s WHERE ` + countyOnly + ` ORDER BY s.county_code, s.name`,
	},
	{
		ID:          "sports_venue",
		Description: "運動部全國運動場館，含場館分類與開放情形。",
		HasCounty:   true,
		Fields: []Field{
			{"name", "string", "", "場館名稱"},
			countyField,
			{"town", "string", "", "鄉鎮市區"},
			{"category", "string", "", "場館分類"},
			{"open_status", "string", "", "開放情形"},
			{"lat", "number", "", "緯度"},
			{"lng", "number", "", "經度"},
		},
		LatestSQL: `
			SELECT s.name, s.county_code, s.town, s.category, s.open_status, s.lat::float8, s.lng::float8
			  FROM data.sports_venue s WHERE ` + countyOnly + ` ORDER BY s.county_code, s.name`,
	},
	{
		ID:          "building_permit",
		Description: "內政部核發建築物建造執照統計，每月各縣市的件數、住宅件數與總樓地板面積，保留最近三年。area 是縣市代碼，TW 是全國。latest 是最新月份。",
		Fields: []Field{
			{"month", "date", "", "月份（該月 1 日）"},
			{"area", "string", "", "縣市代碼，TW 為全國"},
			{"cases", "number", "件", "建造執照件數"},
			{"home_cases", "number", "件", "住宅類件數"},
			{"floor_area", "number", "平方公尺", "總樓地板面積"},
		},
		LatestSQL: `
			SELECT s.month, s.area, s.cases::float8, s.home_cases::float8, s.floor_area::float8 FROM data.building_permit s
			 WHERE s.month = (SELECT max(month) FROM data.building_permit) ORDER BY s.area`,
	},
	{
		ID:          "company_county",
		Description: "經濟部公司登記家數異動統計，每月各縣市新設立、解散撤銷及廢止與月底現有的公司家數和資本額，保留最近三年。area 是縣市代碼，TW 是全國。latest 是最新月份。",
		Fields: []Field{
			{"month", "date", "", "月份（該月 1 日）"},
			{"area", "string", "", "縣市代碼，TW 為全國"},
			{"new_count", "number", "家", "新設立家數"},
			{"new_capital", "number", "百萬元", "新設立資本額"},
			{"closed_count", "number", "家", "解散、撤銷及廢止家數"},
			{"closed_capital", "number", "百萬元", "解散、撤銷及廢止資本額"},
			{"total_count", "number", "家", "月底現有家數"},
			{"total_capital", "number", "百萬元", "月底現有資本額"},
		},
		LatestSQL: `
			SELECT s.month, s.area, s.new_count::float8, s.new_capital::float8, s.closed_count::float8, s.closed_capital::float8,
			       s.total_count::float8, s.total_capital::float8 FROM data.company_county s
			 WHERE s.month = (SELECT max(month) FROM data.company_county) ORDER BY s.area`,
	},
	{
		ID:          "low_income",
		Description: "全國低收入戶與中低收入戶的戶數與人數，每年一筆。",
		Fields: []Field{
			{"year", "integer", "", "西元年"},
			{"li_households", "number", "戶", "低收入戶戶數"},
			{"li_persons", "number", "人", "低收入戶人數"},
			{"mli_households", "number", "戶", "中低收入戶戶數"},
			{"mli_persons", "number", "人", "中低收入戶人數"},
		},
		LatestSQL: `
			SELECT s.year, s.li_households::float8, s.li_persons::float8, s.mli_households::float8, s.mli_persons::float8
			  FROM data.low_income s ORDER BY s.year`,
	},
	{
		ID:          "welfare_facility",
		Description: "衛福部登錄的社會福利機構，含機構類別代碼、地址與座標。",
		HasCounty:   true,
		Fields: []Field{
			{"code", "string", "", "社福機構代碼"},
			{"name", "string", "", "機構名稱"},
			countyField,
			{"category", "string", "", "主類別代碼"},
			{"subcategory", "string", "", "次類別代碼"},
			{"address", "string", "", "地址"},
			{"lat", "number", "", "緯度"},
			{"lng", "number", "", "經度"},
		},
		LatestSQL: `
			SELECT s.code, s.name, s.county_code, s.category, s.subcategory, s.address, s.lat::float8, s.lng::float8
			  FROM data.welfare_facility s WHERE ` + countyOnly + ` ORDER BY s.county_code, s.code`,
	},
	{
		ID:          "parental_leave",
		Description: "就業保險育嬰留職停薪津貼每月核付人數與金額，分男女。latest 是最近 24 個月。",
		Fields: []Field{
			{"month", "date", "", "月份（該月 1 日）"},
			{"male", "number", "人", "男性核付人數"},
			{"female", "number", "人", "女性核付人數"},
			{"male_amount", "number", "元", "男性核付金額"},
			{"female_amount", "number", "元", "女性核付金額"},
		},
		LatestSQL: `
			SELECT s.month, s.male::float8, s.female::float8, s.male_amount::float8, s.female_amount::float8
			  FROM data.parental_leave s ORDER BY s.month DESC LIMIT 24`,
	},
	{
		ID:          "death_cause",
		Description: "衛福部死因統計（138 分類），各縣市各死因的死亡人數，保留最近五年。latest 是最新一年。",
		HasCounty:   true,
		Fields: []Field{
			{"year", "integer", "", "西元年"},
			countyField,
			{"cause", "string", "", "死因"},
			{"deaths", "number", "人", "死亡人數"},
		},
		LatestSQL: `
			SELECT s.year, s.county_code, s.cause, s.deaths::float8 FROM data.death_cause s
			 WHERE ` + countyOnly + ` AND s.year = (SELECT max(year) FROM data.death_cause)
			 ORDER BY s.county_code, s.deaths DESC`,
	},
	{
		ID:          "cancer_incidence",
		Description: "國健署癌症登記的發生統計，各縣市、性別、癌別的年齡標準化發生率（每十萬人）與發生數，保留最近十年。area 是縣市代碼，TW 是全國。latest 是最新一年。",
		Fields: []Field{
			{"year", "integer", "", "診斷年"},
			{"area", "string", "", "縣市代碼，TW 為全國"},
			{"sex", "string", "", "全、男、女"},
			{"cancer", "string", "", "癌別，全癌症為合計"},
			{"asr", "number", "每十萬人", "年齡標準化發生率"},
			{"cases", "number", "人", "發生數"},
		},
		LatestSQL: `
			SELECT s.year, s.area, s.sex, s.cancer, s.asr::float8, s.cases::float8 FROM data.cancer_incidence s
			 WHERE s.year = (SELECT max(year) FROM data.cancer_incidence) ORDER BY s.area, s.sex, s.cases DESC`,
	},
	{
		ID:          "car_park",
		Description: "TDX 的路外停車場名冊與總車位數，每月更新。car_park_id 是「縣市代碼:停車場代碼」。",
		HasCounty:   true,
		Fields: []Field{
			{"car_park_id", "string", "", "停車場代碼"},
			{"name", "string", "", "停車場名稱"},
			countyField,
			{"address", "string", "", "地址"},
			{"total_spaces", "integer", "格", "總車位數，沒有資料時為 null"},
			{"lat", "number", "", "緯度"},
			{"lng", "number", "", "經度"},
		},
		LatestSQL: `
			SELECT s.car_park_id, s.name, s.county_code, s.address, s.total_spaces, s.lat::float8, s.lng::float8
			  FROM data.car_park s WHERE ` + countyOnly + ` ORDER BY s.county_code, s.car_park_id`,
	},
	{
		ID:          "bus_stop",
		Description: "TDX 的市區公車站牌，每月更新。同一個站位（station_id）可能有多個站牌。",
		HasCounty:   true,
		Fields: []Field{
			{"stop_uid", "string", "", "站牌代碼"},
			{"station_id", "string", "", "站位代碼"},
			{"name", "string", "", "站牌名稱"},
			countyField,
			{"lat", "number", "", "緯度"},
			{"lng", "number", "", "經度"},
		},
		LatestSQL: `
			SELECT s.stop_uid, s.station_id, s.name, s.county_code, s.lat::float8, s.lng::float8
			  FROM data.bus_stop s WHERE ` + countyOnly + ` ORDER BY s.county_code, s.stop_uid`,
	},
	{
		ID:          "market_daily",
		Description: "每日新台幣匯率（美元、日圓、歐元、人民幣，每 1 單位外幣兌新台幣，日圓與歐元由美元交叉換算）與加權股價指數收盤。來源只提供當月，本站逐日累積。latest 是最新一天。",
		Fields: []Field{
			{"date", "date", "", "日期"},
			{"series", "string", "", "美元、日圓、歐元、人民幣、加權指數"},
			{"value", "number", "", "匯率或指數"},
		},
		LatestSQL: `
			SELECT s.date, s.series, s.value::float8 FROM data.market_daily s
			 WHERE s.date = (SELECT max(date) FROM data.market_daily m WHERE m.series = s.series) ORDER BY s.series`,
	},
	{
		ID:          "trade",
		Description: "財政部進出口貿易值，每月出口與進口總額（百萬美元）。各國別的每月金額見網站的金融與貿易頁。latest 是最近 24 個月。",
		Fields: []Field{
			{"month", "date", "", "月份（該月 1 日）"},
			{"exports", "number", "百萬美元", "出口總值"},
			{"imports", "number", "百萬美元", "進口總值"},
		},
		LatestSQL: `
			SELECT s.month, s.exports::float8, s.imports::float8 FROM data.trade_month s ORDER BY s.month DESC LIMIT 24`,
	},
	{
		ID:          "industry_stat",
		Description: "經濟部工業生產指數（110 年 = 100），每月各行業一筆。外銷訂單金額見網站的金融與貿易頁。latest 是最新月份。",
		Fields: []Field{
			{"month", "date", "", "月份（該月 1 日）"},
			{"industry", "string", "", "行業別，工業為總指數"},
			{"value", "number", "", "生產指數"},
		},
		LatestSQL: `
			SELECT s.month, s.industry, s.value::float8 FROM data.industry_index s
			 WHERE s.month = (SELECT max(month) FROM data.industry_index) ORDER BY s.industry`,
	},
	{
		ID:          "visitor_arrival",
		Description: "觀光署的來台旅客人次，每年按國籍（含各洲小計與總計）。latest 是最新一年。",
		Fields: []Field{
			{"year", "integer", "", "西元年"},
			{"region", "string", "", "地區"},
			{"country", "string", "", "國籍或小計"},
			{"visitors", "number", "人次", "來台旅客人次"},
		},
		LatestSQL: `
			SELECT s.year, s.region, s.country, s.visitors::float8 FROM data.visitor_year s
			 WHERE s.year = (SELECT max(year) FROM data.visitor_year) ORDER BY s.visitors DESC`,
	},
	{
		ID:          "crop_output",
		Description: "農業部的農產品生產量（公噸）與產值（千元），每年各作物一筆。latest 是最新一年。",
		Fields: []Field{
			{"year", "integer", "", "西元年"},
			{"crop", "string", "", "作物"},
			{"output", "number", "公噸", "生產量"},
			{"value", "number", "千元", "產值"},
		},
		LatestSQL: `
			SELECT s.year, s.crop, s.output::float8, s.value::float8 FROM data.crop_output s
			 WHERE s.year = (SELECT max(year) FROM data.crop_output) ORDER BY s.value DESC NULLS LAST`,
	},
	{
		ID:          "election",
		Description: "中選會選舉資料庫的總統（2012 起）、立委不分區政黨票（2012 起）與直轄市長及縣市長（2014 起）結果，全國與各縣市的得票數、得票率與投票率由投開票所資料加總。區域立委、縣市議員與鄉鎮市區得票在網站的選舉頁。area 是縣市代碼，TW 是全國。latest 是最近一次總統選舉。",
		Fields: []Field{
			{"election_id", "string", "", "選舉代碼，例如 2024-president、2024-party、2022-mayor"},
			{"area", "string", "", "縣市代碼，TW 為全國"},
			{"cand_no", "string", "", "號次"},
			{"name", "string", "", "候選人或政黨"},
			{"party", "string", "", "推薦政黨"},
			{"votes", "number", "票", "得票數"},
			{"pct", "number", "%", "得票率"},
			{"elected", "boolean", "", "是否當選（政黨票一律 false）"},
		},
		LatestSQL: `
			SELECT s.election_id, s.area, s.cand_no, s.name, s.party, s.votes::float8, s.pct::float8, s.elected
			  FROM data.election_result s
			 WHERE s.election_id = (SELECT election_id FROM data.election WHERE kind = 'president' ORDER BY year DESC LIMIT 1)
			 ORDER BY s.area, s.votes DESC`,
	},
	{
		ID:          "referendum",
		Description: "中選會全國性公民投票的計票結果，全國與各縣市的同意票、不同意票與投票率。同意票占有效票的比例是 agree_pct。latest 是全國結果。",
		Fields: []Field{
			{"case_no", "integer", "", "公投案號"},
			{"year", "integer", "", "投票年"},
			{"title", "string", "", "案由簡述"},
			{"electorate", "number", "人", "投票權人數"},
			{"agree", "number", "票", "同意票"},
			{"disagree", "number", "票", "不同意票"},
			{"turnout_pct", "number", "%", "投票率"},
			{"agree_pct", "number", "%", "同意票占有效票"},
			{"passed", "boolean", "", "是否通過"},
		},
		LatestSQL: `
			SELECT s.case_no, s.year, s.title, s.electorate::float8, s.agree::float8, s.disagree::float8,
			       s.turnout_pct::float8, s.agree_pct::float8, s.passed
			  FROM data.referendum s ORDER BY s.case_no`,
	},
	{
		ID:          "election_live",
		Description: "選舉日的縣市長即時開票，每分鐘從中選會更新各縣市候選人得票數與得票率，開票前得票為 null。最終結果以中選會公告為準。",
		HasCounty:   true,
		Fields: []Field{
			countyField,
			{"cand_no", "integer", "", "號次"},
			{"name", "string", "", "候選人"},
			{"party", "string", "", "推薦政黨"},
			{"votes", "number", "票", "得票數"},
			{"pct", "number", "%", "得票率"},
			{"elected", "boolean", "", "中選會是否已標示當選"},
		},
		LatestSQL: `
			SELECT s.county_code, s.cand_no, s.name, s.party, s.votes::float8, s.pct::float8, s.elected
			  FROM data.election_live s WHERE ` + countyOnly + ` ORDER BY s.county_code, s.cand_no`,
	},
	{
		ID:          "protection_case",
		Description: "衛福部保護服務司的家庭暴力（成人保護）與兒少保護通報，每年依縣市、被害人性別與雙方關係（親密關係、直系親屬、其他家屬、非家屬、不詳）彙總件數。latest 是最新一年。",
		HasCounty:   true,
		Fields: []Field{
			{"year", "integer", "", "西元年"},
			{"kind", "string", "", "家庭暴力或兒少保護"},
			countyField,
			{"gender", "string", "", "被害人性別：男、女、不詳"},
			{"relation", "string", "", "雙方關係"},
			{"cases", "integer", "件", "通報件數"},
		},
		LatestSQL: `
			SELECT s.year, s.kind, s.county_code, s.gender, s.relation, s.cases FROM data.protection_case s
			 WHERE ` + countyOnly + ` AND s.year = (SELECT max(year) FROM data.protection_case)
			 ORDER BY s.kind, s.county_code, s.cases DESC`,
	},
	{
		ID:          "fishery",
		Description: "農業部的漁業生產量（公噸），每年依縣市與漁業別（遠洋、近海、沿岸、養殖等）。area 是縣市代碼，TW 是全國。latest 是最新一年。",
		Fields: []Field{
			{"year", "integer", "", "西元年"},
			{"area", "string", "", "縣市代碼，TW 為全國"},
			{"fishery", "string", "", "漁業別"},
			{"tons", "number", "公噸", "生產量"},
		},
		LatestSQL: `
			SELECT s.year, s.area, s.fishery, s.tons::float8 FROM data.fishery s
			 WHERE s.year = (SELECT max(year) FROM data.fishery) ORDER BY s.area, s.tons DESC`,
	},
}

var townSiteFields = []Field{
	{"geocode", "string", "", "鄉鎮代碼（8 碼）"},
	countyField,
	{"name", "string", "", "鄉鎮市區名稱"},
	lonField, latField,
}

const (
	townSitesSQL = `
			SELECT s.geocode, s.county_code, s.name, ` + lonLat + `
			  FROM ref.forecast_town s WHERE ` + countyCond + ` ORDER BY s.geocode`
	townPeriodKey = `f.geocode || to_char(f.starts_at AT TIME ZONE 'Asia/Taipei', 'YYYYMMDDHH24')`
	sunMoonCols   = `s.county_code, s.date, to_char(s.civil_dawn, 'HH24:MI'), to_char(s.sunrise, 'HH24:MI'), s.sunrise_az,
	         to_char(s.sun_transit, 'HH24:MI'), s.sun_transit_alt, to_char(s.sunset, 'HH24:MI'), s.sunset_az,
	         to_char(s.civil_dusk, 'HH24:MI'), to_char(s.moonrise, 'HH24:MI'), s.moonrise_az,
	         to_char(s.moon_transit, 'HH24:MI'), s.moon_transit_alt, to_char(s.moonset, 'HH24:MI'), s.moonset_az`
	advisoryCols = `s.event, s.effective, s.onset, s.expires, s.headline, s.level, s.color, s.description, s.instruction,
	         s.web, (SELECT string_agg(c.name || a.town, '、' ORDER BY c.sort_order, a.town)
	                   FROM data.weather_advisory_area a JOIN ref.county c ON c.code = a.county_code
	                  WHERE a.event = s.event AND a.effective = s.effective)`
	marineCols = `o.station_id, o.observed_at, o.tide_height_m::float8, o.tide_level, o.wave_height_m::float8, o.wave_dir,
	         o.wave_period_s::float8, o.sea_temp_c::float8, o.air_temp_c::float8, o.pressure_hpa::float8, o.wind_ms::float8,
	         o.wind_dir`
	tsunamiCols = `s.tsunami_no, s.report_seq, s.issued_at, s.valid_until, s.report_type, s.report_color, s.content,
	         s.report_url, s.origin_time, s.source, s.location, ST_X(s.geom), ST_Y(s.geom), s.magnitude::float8,
	         s.depth_km::float8`
)
