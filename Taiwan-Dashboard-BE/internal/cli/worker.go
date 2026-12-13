// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package cli

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"dashboard.tw/backend/internal/analytics"
	"dashboard.tw/backend/internal/auth"
	"dashboard.tw/backend/internal/config"
	"dashboard.tw/backend/internal/db"
	"dashboard.tw/backend/internal/opendata"
	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/r2"
	"dashboard.tw/backend/internal/sources/accidenta2"
	"dashboard.tw/backend/internal/sources/agri"
	"dashboard.tw/backend/internal/sources/agridisaster"
	"dashboard.tw/backend/internal/sources/alerts"
	"dashboard.tw/backend/internal/sources/animal"
	"dashboard.tw/backend/internal/sources/aqi"
	"dashboard.tw/backend/internal/sources/aviation"
	"dashboard.tw/backend/internal/sources/bike"
	"dashboard.tw/backend/internal/sources/celestrak"
	"dashboard.tw/backend/internal/sources/consumer"
	"dashboard.tw/backend/internal/sources/crime"
	"dashboard.tw/backend/internal/sources/culture"
	"dashboard.tw/backend/internal/sources/cwa"
	"dashboard.tw/backend/internal/sources/debris"
	"dashboard.tw/backend/internal/sources/disease"
	"dashboard.tw/backend/internal/sources/drinkwater"
	"dashboard.tw/backend/internal/sources/drug"
	"dashboard.tw/backend/internal/sources/earthquake"
	"dashboard.tw/backend/internal/sources/economy"
	"dashboard.tw/backend/internal/sources/eduresource"
	"dashboard.tw/backend/internal/sources/ems"
	"dashboard.tw/backend/internal/sources/energy"
	"dashboard.tw/backend/internal/sources/enforcement"
	"dashboard.tw/backend/internal/sources/enso"
	"dashboard.tw/backend/internal/sources/ev"
	"dashboard.tw/backend/internal/sources/factory"
	"dashboard.tw/backend/internal/sources/fire"
	"dashboard.tw/backend/internal/sources/flood"
	"dashboard.tw/backend/internal/sources/food"
	"dashboard.tw/backend/internal/sources/fuel"
	"dashboard.tw/backend/internal/sources/geocloud"
	"dashboard.tw/backend/internal/sources/groundwater"
	"dashboard.tw/backend/internal/sources/housing"
	"dashboard.tw/backend/internal/sources/invoice"
	"dashboard.tw/backend/internal/sources/jobs"
	"dashboard.tw/backend/internal/sources/labor"
	"dashboard.tw/backend/internal/sources/laborins"
	"dashboard.tw/backend/internal/sources/library"
	"dashboard.tw/backend/internal/sources/ltcstat"
	"dashboard.tw/backend/internal/sources/migrant"
	"dashboard.tw/backend/internal/sources/moenvcase"
	"dashboard.tw/backend/internal/sources/moenvstat"
	"dashboard.tw/backend/internal/sources/newresident"
	"dashboard.tw/backend/internal/sources/nhi"
	"dashboard.tw/backend/internal/sources/ookla"
	"dashboard.tw/backend/internal/sources/osm"
	"dashboard.tw/backend/internal/sources/outage"
	"dashboard.tw/backend/internal/sources/population"
	"dashboard.tw/backend/internal/sources/power"
	"dashboard.tw/backend/internal/sources/rail"
	"dashboard.tw/backend/internal/sources/reservoir"
	"dashboard.tw/backend/internal/sources/resources"
	"dashboard.tw/backend/internal/sources/river"
	"dashboard.tw/backend/internal/sources/school"
	"dashboard.tw/backend/internal/sources/snapshot"
	"dashboard.tw/backend/internal/sources/solar"
	"dashboard.tw/backend/internal/sources/stats"
	"dashboard.tw/backend/internal/sources/tdx"
	"dashboard.tw/backend/internal/sources/telecom"
	"dashboard.tw/backend/internal/sources/tourism"
	"dashboard.tw/backend/internal/sources/traffic"
	"dashboard.tw/backend/internal/sources/transit"
	"dashboard.tw/backend/internal/sources/vehicle"
	"dashboard.tw/backend/internal/sources/waste"
	"dashboard.tw/backend/internal/sources/watersupply"
	"dashboard.tw/backend/internal/sources/weather"
	"dashboard.tw/backend/internal/sources/welfare"
)

type scheduled struct {
	pipeline pipeline.Pipeline
	schedule pipeline.Schedule
}

func registry(cfg config.Config) []scheduled {
	h, m := time.Hour, time.Minute
	reg := []scheduled{
		{&reservoir.RefPipeline{DailyURL: reservoir.DefaultDailyURL, BasicURL: reservoir.DefaultBasicURL},
			pipeline.Schedule{Every: 24 * h, Offset: 10*h + 5*m}}, // daily figures are entered by 09:30
		{&reservoir.ObsPipeline{URL: reservoir.DefaultRealtimeURL},
			pipeline.Schedule{Every: 2 * h, Offset: 20 * m}},
		{&river.StationPipeline{URL: river.DefaultStationURL},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 5*h + 20*m}},
		{&river.LevelPipeline{URL: river.DefaultLevelURL},
			pipeline.Schedule{Every: 15 * m, Offset: 7 * m}},
		{&outage.WaterPipeline{Source: "twc", URL: outage.DefaultTWCURL},
			pipeline.Schedule{Every: h, Offset: 12 * m}},
		{&outage.WaterPipeline{Source: "taipei", URL: outage.DefaultTaipeiURL},
			pipeline.Schedule{Every: h, Offset: 14 * m}},
		{&outage.PowerPipeline{URL: outage.DefaultPowerURL},
			pipeline.Schedule{Every: h, Offset: 2 * m}},
		{&earthquake.Pipeline{Kind: "significant", URL: earthquake.DefaultSignificantURL, APIKey: cfg.CwaAPIKey},
			pipeline.Schedule{Every: m}},
		{&earthquake.Pipeline{Kind: "local", URL: earthquake.DefaultLocalURL, APIKey: cfg.CwaAPIKey},
			pipeline.Schedule{Every: m, Offset: 20 * time.Second}},
		{&earthquake.TsunamiPipeline{URL: earthquake.DefaultTsunamiURL, APIKey: cfg.CwaAPIKey},
			pipeline.Schedule{Every: m, Offset: 40 * time.Second}},
		{&weather.TyphoonPipeline{URL: weather.DefaultTyphoonURL, APIKey: cfg.CwaAPIKey},
			pipeline.Schedule{Every: h, Offset: 3 * m}},
		{&weather.TyphoonWarningPipeline{URL: weather.DefaultTyphoonWarningURL, APIKey: cfg.CwaAPIKey},
			pipeline.Schedule{Every: m, Offset: 10 * time.Second}},
		{&weather.WarningPipeline{URL: weather.DefaultWarningURL, APIKey: cfg.CwaAPIKey},
			pipeline.Schedule{Every: m, Offset: 30 * time.Second}},
		{&weather.RainPipeline{URL: weather.DefaultRainURL, APIKey: cfg.CwaAPIKey},
			pipeline.Schedule{Every: 10 * m, Offset: 2 * m}},
		{&weather.ObsPipeline{HourlyURL: weather.DefaultObsHourlyURL, TenMinURL: weather.DefaultObsTenMinURL, APIKey: cfg.CwaAPIKey},
			pipeline.Schedule{Every: 10 * m, Offset: 3 * m}},
		{&weather.ForecastPipeline{URL: weather.DefaultForecastURL, APIKey: cfg.CwaAPIKey},
			pipeline.Schedule{Every: h, Offset: 8 * m}},
		{&weather.TownForecastPipeline{URL: weather.DefaultTownForecastURL, APIKey: cfg.CwaAPIKey},
			pipeline.Schedule{Every: 3 * h, Offset: 25 * m}},
		{&weather.TownForecastPipeline{Week: true, URL: weather.DefaultTownForecastURL, APIKey: cfg.CwaAPIKey},
			pipeline.Schedule{Every: 6 * h, Offset: 40 * m}},
		{&weather.TidePipeline{URL: weather.DefaultTideURL, APIKey: cfg.CwaAPIKey},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 3*h + 15*m}},
		{&weather.SunMoonPipeline{SunURL: weather.DefaultSunURL, MoonURL: weather.DefaultMoonURL, APIKey: cfg.CwaAPIKey},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 35 * m}},
		{&weather.MarinePipeline{URL: weather.DefaultMarineURL, StationsURL: weather.DefaultMarineStationsURL, APIKey: cfg.CwaAPIKey},
			pipeline.Schedule{Every: 2 * h, Offset: 33 * m}},
		{&population.ForeignPipeline{URL: population.DefaultForeignURL},
			pipeline.Schedule{Every: 30 * 24 * h, Offset: 8*h + 25*m}},
		{&population.EducationPipeline{URL: population.DefaultEducationURL},
			pipeline.Schedule{Every: 30 * 24 * h, Offset: 8*h + 35*m}},
		{&crime.Pipeline{URL: crime.DefaultURL},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 8*h + 45*m}},
		{&resources.ERPipeline{URL: resources.DefaultERURL},
			pipeline.Schedule{Every: 56 * 24 * h, Offset: 4*24*h + 8*h + 55*m}},
		{&nhi.IndicatorPipeline{Base: nhi.DefaultBase},
			pipeline.Schedule{Every: 56 * 24 * h, Offset: 3*24*h + 9*h + 5*m}},
		{&nhi.ImagingPipeline{Base: nhi.DefaultBase},
			pipeline.Schedule{Every: 91 * 24 * h, Offset: 6*24*h + 9*h + 15*m}},
		{&nhi.SelfPayPipeline{Base: nhi.DefaultBase},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 24*h + 9*h + 25*m}},
		{&nhi.HomeCarePipeline{Base: nhi.DefaultBase},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 2*24*h + 9*h + 35*m}},
		{&nhi.DrugPipeline{Base: nhi.DefaultBase},
			pipeline.Schedule{Every: 56 * 24 * h, Offset: 5*24*h + 9*h + 45*m}},
		{&stats.UnempPipeline{URL: stats.DefaultUnempURL}, pipeline.Schedule{Every: 7 * 24 * h, Offset: 10*h + 5*m}},
		{&stats.WagePipeline{URL: stats.DefaultWageURL}, pipeline.Schedule{Every: 7 * 24 * h, Offset: 10*h + 10*m}},
		{&stats.InjuryPipeline{Base: stats.DataGovBase}, pipeline.Schedule{Every: 7 * 24 * h, Offset: 10*h + 15*m}},
		{&stats.TaxPipeline{RegionURL: stats.DefaultTaxRegionURL, MonthURL: stats.DefaultTaxMonthURL},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 10*h + 20*m}},
		{&stats.AEDPipeline{URL: stats.DefaultAEDURL}, pipeline.Schedule{Every: 7 * 24 * h, Offset: 10*h + 25*m}},
		{&stats.ToiletPipeline{URL: stats.DefaultToiletURL, APIKey: cfg.MoenvAPIKey},
			pipeline.Schedule{Every: 30 * 24 * h, Offset: 10*h + 30*m}},
		{&stats.LibraryPipeline{URL: stats.DefaultLibraryURL}, pipeline.Schedule{Every: 30 * 24 * h, Offset: 10*h + 35*m}},
		{&stats.SportsPipeline{URL: stats.DefaultSportsURL}, pipeline.Schedule{Every: 30 * 24 * h, Offset: 10*h + 40*m}},
		{&stats.PermitPipeline{URL: stats.DefaultPermitURL}, pipeline.Schedule{Every: 7 * 24 * h, Offset: 10*h + 45*m}},
		{&stats.CompanyPipeline{Base: stats.DataGovBase}, pipeline.Schedule{Every: 24 * h, Offset: 10*h + 47*m}},
		{&stats.LowIncomePipeline{URL: stats.DefaultLowIncomeURL}, pipeline.Schedule{Every: 30 * 24 * h, Offset: 10*h + 50*m}},
		{&stats.WelfareFacPipeline{URL: stats.DefaultWelfareFacURL}, pipeline.Schedule{Every: 30 * 24 * h, Offset: 10*h + 55*m}},
		{&stats.ParentalPipeline{Base: stats.DataGovBase}, pipeline.Schedule{Every: 30 * 24 * h, Offset: 11*h + 5*m}},
		{&stats.DeathPipeline{URL: stats.DefaultDeathURL}, pipeline.Schedule{Every: 30 * 24 * h, Offset: 11*h + 10*m}},
		{&stats.CancerPipeline{URL: stats.DefaultCancerURL}, pipeline.Schedule{Every: 30 * 24 * h, Offset: 11*h + 15*m}},
		{&stats.MarketPipeline{FXURL: stats.DefaultFXURL, TAIEXURL: stats.DefaultTAIEXURL},
			pipeline.Schedule{Every: 24 * h, Offset: 16*h + 30*m}},
		{&stats.TradePipeline{TotalURL: stats.DefaultTradeURL, ExportsURL: stats.DefaultExportsURL, ImportsURL: stats.DefaultImportsURL},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 11*h + 20*m}},
		{&stats.IndustryPipeline{IPIURL: stats.DefaultIPIURL, OrdersURL: stats.DefaultOrdersURL},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 11*h + 25*m}},
		{&stats.VisitorPipeline{URL: stats.DefaultVisitorURL}, pipeline.Schedule{Every: 30 * 24 * h, Offset: 11*h + 30*m}},
		{&stats.CropPipeline{URL: stats.DefaultCropURL}, pipeline.Schedule{Every: 30 * 24 * h, Offset: 11*h + 35*m}},
		{&stats.CPIItemPipeline{URL: stats.DefaultCPIItemURL}, pipeline.Schedule{Every: 7 * 24 * h, Offset: 11*h + 47*m}},
		{&stats.BusinessCountPipeline{Base: stats.DataGovBase}, pipeline.Schedule{Every: 7 * 24 * h, Offset: 11*h + 52*m}},
		{&stats.BusinessTaxPipeline{Base: stats.DataGovBase}, pipeline.Schedule{Every: 7 * 24 * h, Offset: 11*h + 57*m}},
		{&population.DependencyPipeline{URL: population.DefaultDependencyURL}, pipeline.Schedule{Every: 7 * 24 * h, Offset: 12*h + 37*m}},
		{&energy.CrudePipeline{URL: energy.DefaultCrudeURL}, pipeline.Schedule{Every: 24 * h, Offset: 9*h + 52*m}},
		{&energy.ConsumptionPipeline{URL: energy.DefaultConsumptionURL}, pipeline.Schedule{Every: 7 * 24 * h, Offset: 9*h + 28*m}},
		{&moenvstat.RecyclingPipeline{URL: moenvstat.DefaultRecyclingURL, APIKey: cfg.MoenvAPIKey},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 12*h + 7*m}},
		{&moenvstat.AQIDaysPipeline{URL: moenvstat.DefaultAQIDaysURL, APIKey: cfg.MoenvAPIKey},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 12*h + 17*m}},
		{&moenvstat.TrophicPipeline{URL: moenvstat.DefaultTrophicURL, APIKey: cfg.MoenvAPIKey},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 12*h + 27*m}},
		{&watersupply.DroughtPipeline{URL: watersupply.DefaultDroughtURL},
			pipeline.Schedule{Every: 24 * h, Offset: 12*h + 40*m}},
		{&watersupply.UsePipeline{URL: watersupply.DefaultUseURL},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 12*h + 45*m}},
		{&watersupply.CoveragePipeline{URL: watersupply.DefaultCoverageURL},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 12*h + 50*m}},
		{&vehicle.Pipeline{Base: vehicle.DefaultBase}, pipeline.Schedule{Every: 7 * 24 * h, Offset: 8*h + 53*m}},
		{&moenvcase.ComplaintPipeline{URL: moenvcase.DefaultComplaintURL, APIKey: cfg.MoenvAPIKey},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 14*h + 11*m}},
		{&moenvcase.FineCountPipeline{URL: moenvcase.DefaultFineCountURL, APIKey: cfg.MoenvAPIKey},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 14*h + 21*m}},
		{&moenvcase.FineAmountPipeline{URL: moenvcase.DefaultFineAmountURL, APIKey: cfg.MoenvAPIKey},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 14*h + 31*m}},
		{&consumer.DrugRecallPipeline{URL: consumer.DefaultDrugRecallURL}, pipeline.Schedule{Every: 24 * h, Offset: 13*h + 13*m}},
		{&consumer.FoodAdPipeline{URL: consumer.DefaultFoodAdURL}, pipeline.Schedule{Every: 24 * h, Offset: 13*h + 23*m}},
		{&consumer.InspectionPipeline{URL: consumer.DefaultInspectionURL}, pipeline.Schedule{Every: 7 * 24 * h, Offset: 13*h + 33*m}},
		{&labor.Pipeline{Sources: labor.DefaultSources}, pipeline.Schedule{Every: 7 * 24 * h, Offset: 14*h + 43*m}},
		{&solar.Pipeline{URL: solar.DefaultURL},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 13*h + 47*m}},
		{&tourism.SpotPipeline{URL: tourism.DefaultSpotURL},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 6*h + 36*m}},
		{&telecom.Pipeline{URL: telecom.DefaultURL}, pipeline.Schedule{Every: 7 * 24 * h, Offset: 7*h + 23*m}},
		{&factory.RegistryPipeline{IndexURL: factory.DefaultRegistryIndexURL}, pipeline.Schedule{Every: 7 * 24 * h, Offset: 15*h + 3*m}},
		{&factory.OperatingPipeline{URL: factory.DefaultOperatingURL}, pipeline.Schedule{Every: 7 * 24 * h, Offset: 15*h + 13*m}},
		{&eduresource.CramPipeline{URL: eduresource.DefaultCramURL, Cities: eduresource.DefaultCramCities}, pipeline.Schedule{Every: 7 * 24 * h, Offset: 13*h + 17*m}},
		{&eduresource.KindergartenPipeline{URL: eduresource.DefaultKindergartenURL}, pipeline.Schedule{Every: 7 * 24 * h, Offset: 13*h + 27*m}},
		{&jobs.MonthPipeline{Base: jobs.DataGovBase}, pipeline.Schedule{Every: 7 * 24 * h, Offset: 15*h + 23*m}},
		{&jobs.YearPipeline{Sources: jobs.DefaultYearSources}, pipeline.Schedule{Every: 7 * 24 * h, Offset: 15*h + 33*m}},
		{&culture.Pipeline{URL: culture.DefaultURL}, pipeline.Schedule{Every: 24 * h, Offset: 6*h + 23*m}},
		{&ems.Pipeline{URL: ems.DefaultURL},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 13*h + 37*m}},
		{&ltcstat.ElderHomePipeline{Base: ltcstat.DataGovBase}, pipeline.Schedule{Every: 7 * 24 * h, Offset: 16*h + 13*m}},
		{&ltcstat.HistoryPipeline{Base: ltcstat.DataGovBase}, pipeline.Schedule{Every: 30 * 24 * h, Offset: 16*h + 17*m}},
		{&enforcement.Pipeline{URL: enforcement.DefaultURL}, pipeline.Schedule{Every: 7 * 24 * h, Offset: 15*h + 53*m}},
		{&migrant.CountyPipeline{Base: migrant.DataGovBase}, pipeline.Schedule{Every: 7 * 24 * h, Offset: 17*h + 41*m}},
		{&migrant.SectorPipeline{Base: migrant.DataGovBase}, pipeline.Schedule{Every: 7 * 24 * h, Offset: 17*h + 43*m}},
		{&library.Pipeline{URL: library.DefaultURL}, pipeline.Schedule{Every: 7 * 24 * h, Offset: 19*h + 29*m}},
		{&groundwater.WellPipeline{URL: groundwater.DefaultWellURL}, pipeline.Schedule{Every: 7 * 24 * h, Offset: 3*24*h + 20*h + 17*m}},
		{&groundwater.LevelPipeline{URL: groundwater.DefaultLevelURL}, pipeline.Schedule{Every: 24 * h, Offset: 20*h + 17*m}},
		{&groundwater.SubsidencePipeline{URL: groundwater.DefaultGNSSURL}, pipeline.Schedule{Every: 7 * 24 * h, Offset: 4*24*h + 20*h + 17*m}},
		{&population.MigrationPipeline{URL: population.DefaultMigrationURL},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 21*h + 23*m}},
		{&invoice.CountyPipeline{URL: invoice.DefaultCountyURL}, pipeline.Schedule{Every: 7 * 24 * h, Offset: 22*h + 7*m}},
		{&invoice.IndustryPipeline{URL: invoice.DefaultIndustryURL}, pipeline.Schedule{Every: 7 * 24 * h, Offset: 24*h + 22*h + 7*m}},
		{&drug.Pipeline{URL: drug.DefaultURL}, pipeline.Schedule{Every: 7 * 24 * h, Offset: 22*h + 23*m}},
		{&agridisaster.Pipeline{IndexURL: agridisaster.DefaultIndexURL, FileURL: agridisaster.DefaultFileURL}, pipeline.Schedule{Every: 7 * 24 * h, Offset: 23*h + 29*m}},
		{&newresident.Pipeline{Base: newresident.DataGovBase}, pipeline.Schedule{Every: 7 * 24 * h, Offset: 23*h + 47*m}},
		{&animal.PopulationPipeline{URL: animal.DefaultPopulationURL},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 23*h + 41*m}},
		{&drinkwater.TapPipeline{URL: drinkwater.DefaultTapURL, APIKey: cfg.MoenvAPIKey},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 1*h + 29*m}},
		{&drinkwater.PackagedPipeline{URL: drinkwater.DefaultPackagedURL, APIKey: cfg.MoenvAPIKey},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 25*h + 29*m}},
		{&laborins.Pipeline{Base: laborins.DataGovBase}, pipeline.Schedule{Every: 7 * 24 * h, Offset: 2*h + 17*m}},
		{&population.IndigenousPipeline{URL: population.DefaultIndigenousURL}, pipeline.Schedule{Every: 7 * 24 * h, Offset: 2*h + 29*m}},
		{&accidenta2.Pipeline{Base: accidenta2.DataGovBase}, pipeline.Schedule{Every: 7 * 24 * h, Offset: 2*h + 53*m}},
		{&crime.TownPipeline{Base: crime.DataGovBase}, pipeline.Schedule{Every: 7 * 24 * h, Offset: 2*h + 41*m}},
		{&ookla.Pipeline{Base: ookla.DefaultBase}, pipeline.Schedule{Every: 7 * 24 * h, Offset: 3*h + 13*m}},
		{&enso.Pipeline{URL: enso.DefaultURL}, pipeline.Schedule{Every: 7 * 24 * h, Offset: 4*h + 27*m}},
		{&celestrak.GPPipeline{URL: celestrak.DefaultGPURL}, pipeline.Schedule{Every: 6 * h, Offset: 1*h + 7*m}},
		{&celestrak.CatPipeline{URL: celestrak.DefaultCatURL}, pipeline.Schedule{Every: 24 * h, Offset: 3*h + 43*m}},
		{&disease.WeeklyPipeline{URLs: disease.DefaultWeeklyURLs},
			pipeline.Schedule{Every: 24 * h, Offset: 9*h + 38*m}},
		{&stats.ElectionLivePipeline{EventID: "2026-local", Name: "2026 地方選舉", CandURL: stats.DefaultLiveCandURL, PhotoURL: stats.DefaultLivePhotoURL,
			CountURLs: stats.DefaultLiveCountURLs, Day: stats.DefaultLiveDay, ShowUntil: "2026-12-31", Dir: cfg.ImageDir},
			pipeline.Schedule{Every: 20 * time.Second}},
		{&stats.ElectionPipeline{URL: stats.DefaultElectionURL}, pipeline.Schedule{Every: 30 * 24 * h, Offset: 4*h + 10*m}},
		{&stats.ReferendumPipeline{URL: stats.DefaultReferendumURL}, pipeline.Schedule{Every: 30 * 24 * h, Offset: 4*h + 40*m}},
		{&stats.ProtectionPipeline{Base: stats.DataGovBase}, pipeline.Schedule{Every: 30 * 24 * h, Offset: 4*h + 30*m}},
		{&stats.FisheryPipeline{URL: stats.DefaultFisheryURL}, pipeline.Schedule{Every: 30 * 24 * h, Offset: 11*h + 40*m}},
		{&school.StudentsPipeline{},
			pipeline.Schedule{Every: 30 * 24 * h, Offset: 8*h + 35*m}},
		{&weather.AdvisoryPipeline{URLs: weather.DefaultAdvisoryURLs, APIKey: cfg.CwaAPIKey},
			pipeline.Schedule{Every: 30 * m, Offset: 50 * time.Second}},
		{&weather.HealthPipeline{URLs: weather.DefaultHealthURLs, APIKey: cfg.CwaAPIKey},
			pipeline.Schedule{Every: 6 * h, Offset: 50 * m}},
		{&weather.ClimatePipeline{NormalURL: weather.DefaultNormalURL, RainURL: weather.DefaultRainDailyURL, APIKey: cfg.CwaAPIKey},
			pipeline.Schedule{Every: 24 * h, Offset: 9*h + 5*m}},
		{&alerts.NCDRPipeline{URL: alerts.DefaultFeedURL},
			pipeline.Schedule{Every: 15 * m, Offset: m}},
		{&alerts.ClosurePipeline{URL: alerts.DefaultClosureURL},
			pipeline.Schedule{Every: 30 * m, Offset: 5 * m}},
		{&traffic.SectionPipeline{URL: traffic.DefaultSectionURL, ShapeURL: traffic.DefaultSectionShapeURL},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 4*h + 40*m}},
		{&traffic.LivePipeline{URL: traffic.DefaultLiveURL},
			pipeline.Schedule{Every: 15 * m, Offset: 2 * m}},
		{&fuel.Pipeline{URL: fuel.DefaultHistoryURL},
			pipeline.Schedule{Every: 24 * h, Offset: 7*h + 20*m}},
		{&resources.MedicalPipeline{},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 5*h + 10*m}},
		{&resources.LTCPipeline{URL: resources.DefaultLTCURL, BedsURL: resources.DefaultLTCBedsURL},
			pipeline.Schedule{Every: 30 * 24 * h, Offset: 5*h + 30*m}},
		{&resources.ShelterPipeline{URL: resources.DefaultShelterURL},
			pipeline.Schedule{Every: h, Offset: 11 * m}},
		{&resources.ShelterReportPipeline{URL: resources.DefaultShelterReportURL},
			pipeline.Schedule{Every: 15 * m, Offset: 6 * m}},
		{&population.Pipeline{},
			pipeline.Schedule{Every: 30 * 24 * h, Offset: 5*h + 50*m}},
		{&traffic.AccidentPipeline{URL: traffic.DefaultAccidentURL},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 6*h + 10*m}},
		{&tourism.AttractionPipeline{URL: tourism.DefaultAttractionURL},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 6*h + 30*m}},
		{&tourism.HotelPipeline{URL: tourism.DefaultHotelURL},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 6*h + 40*m}},
		{&tourism.RestaurantPipeline{URL: tourism.DefaultRestaurantURL},
			pipeline.Schedule{Every: 60 * 24 * h, Offset: 6*h + 45*m}},
		{&river.QualityPipeline{URL: river.DefaultQualityURL, APIKey: cfg.MoenvAPIKey},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 6*h + 50*m}},
		{&power.RenewablePipeline{URL: power.DefaultRenewableURL},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 7*h + 5*m}},
		{&school.Pipeline{},
			pipeline.Schedule{Every: 30 * 24 * h, Offset: 7*h + 35*m}},
		{&population.VitalPipeline{},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 7*h + 45*m}},
		{&welfare.ChildcarePipeline{URL: welfare.DefaultURL},
			pipeline.Schedule{Every: 30 * 24 * h, Offset: 7*h + 55*m}},
		{&power.SalesPipeline{URL: power.DefaultSalesURL},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 8*h + 5*m}},
		{&waste.Pipeline{URL: waste.DefaultURL, APIKey: cfg.MoenvAPIKey},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 8*h + 15*m}},
		{&agri.Pipeline{URL: agri.DefaultURL},
			pipeline.Schedule{Every: 24 * h, Offset: 2*h + 25*m}},
		{&food.Pipeline{URL: food.DefaultURL},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 8*h + 25*m}},
		{&fire.Pipeline{},
			pipeline.Schedule{Every: 30 * 24 * h, Offset: 8*h + 35*m}},
		{&housing.Pipeline{},
			pipeline.Schedule{Every: 3 * 24 * h, Offset: 3*h + 15*m}},
		{&fuel.StationPipeline{URL: fuel.DefaultStationURL},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 8*h + 45*m}},
		{&disease.DenguePipeline{URL: disease.DefaultDengueURL},
			pipeline.Schedule{Every: 24 * h, Offset: 50 * m}},
		{&disease.VisitPipeline{URLs: disease.DefaultVisitURLs},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 9*h + 5*m}},
		{&economy.IndicatorPipeline{CPIURL: economy.DefaultCPIURL, UnemploymentURL: economy.DefaultUnemploymentURL,
			CycleURL: economy.DefaultCycleURL},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 9*h + 15*m}},
		{&economy.IncomePipeline{URL: economy.DefaultIncomeURL},
			pipeline.Schedule{Every: 30 * 24 * h, Offset: 9*h + 25*m}},
		{&animal.AdoptPipeline{URL: animal.DefaultAdoptURL},
			pipeline.Schedule{Every: 12 * h, Offset: 1*h + 35*m}},
		{&animal.StatsPipeline{URL: animal.DefaultStatsURL},
			pipeline.Schedule{Every: 7 * 24 * h, Offset: 9*h + 35*m}},
		{&debris.Pipeline{URL: debris.DefaultURL},
			pipeline.Schedule{Every: 30 * m, Offset: 4 * m}},
		{&flood.Pipeline{LatestURL: flood.DefaultLatestURL, BasicURL: flood.DefaultBasicURL},
			pipeline.Schedule{Every: 30 * m, Offset: 6 * m}},
		{&agri.PoultryPipeline{URL: agri.DefaultPoultryURL},
			pipeline.Schedule{Every: 24 * h, Offset: 9*h + 45*m}},
		{&agri.HogPipeline{URL: agri.DefaultHogURL},
			pipeline.Schedule{Every: 24 * h, Offset: 9*h + 55*m}},
		{&aqi.Pipeline{URL: aqi.DefaultURL, APIKey: cfg.MoenvAPIKey},
			pipeline.Schedule{Every: h, Offset: 25 * m}},
		{&aqi.UVPipeline{URL: aqi.DefaultUVURL, APIKey: cfg.MoenvAPIKey},
			pipeline.Schedule{Every: h, Offset: 15 * m}},
		{&aqi.ForecastPipeline{URL: aqi.DefaultForecastURL, APIKey: cfg.MoenvAPIKey},
			pipeline.Schedule{Every: h, Offset: 5 * m}},
		{&power.GenPipeline{URL: power.DefaultGenURL},
			pipeline.Schedule{Every: 15 * m, Offset: 3 * m}},
		{&power.RegionPipeline{URL: power.DefaultRegionURL},
			pipeline.Schedule{Every: 15 * m, Offset: 4 * m}},
		{&power.LoadPipeline{URL: power.DefaultLoadURL},
			pipeline.Schedule{Every: 15 * m, Offset: 4 * m}},
		{&power.PeakPipeline{URL: power.DefaultLoadURL},
			pipeline.Schedule{Every: 24 * h, Offset: 8*h + 30*m}},
		{&power.DailyPipeline{URL: power.DefaultDailyURL},
			pipeline.Schedule{Every: 24 * h, Offset: 6 * h}},
		{&power.ForecastPipeline{URL: power.DefaultForecastURL},
			pipeline.Schedule{Every: 24 * h, Offset: 6*h + 10*m}},
	}
	if cfg.ImageDir != "" {
		for i, id := range []string{"radar", "satellite"} {
			prod := weather.ImageProducts[id]
			reg = append(reg, scheduled{
				&weather.ImagePipeline{Product: prod, URL: cwa.FileAPI + prod.DataID, APIKey: cfg.CwaAPIKey, Dir: cfg.ImageDir},
				pipeline.Schedule{Every: 5 * m, Offset: time.Duration(i+1) * m},
			})
		}
		reg = append(reg, scheduled{
			&weather.RadarLayerPipeline{URL: weather.DefaultRadarGridURL, APIKey: cfg.CwaAPIKey, Dir: cfg.ImageDir},
			pipeline.Schedule{Every: 5 * m, Offset: 3 * m},
		})
		reg = append(reg, scheduled{
			&weather.CloudPipeline{TileURL: weather.DefaultCloudTileURL, ColorURL: weather.DefaultCloudColorURL, Dir: cfg.ImageDir},
			pipeline.Schedule{Every: 5 * m, Offset: 4 * m},
		})
		reg = append(reg, scheduled{
			&weather.WindPipeline{URL: weather.DefaultWindURL, Dir: cfg.ImageDir},
			pipeline.Schedule{Every: h, Offset: 9 * m},
		})
		reg = append(reg, scheduled{
			&enso.SSTPipeline{URL: enso.DefaultSSTURL, Dir: cfg.ImageDir},
			pipeline.Schedule{Every: 24 * h, Offset: 4*h + 41*m},
		})
		reg = append(reg, scheduled{
			&enso.CurrentPipeline{URL: enso.DefaultCurrentURL, Dir: cfg.ImageDir, Pause: 4 * time.Minute},
			pipeline.Schedule{Every: 24 * h, Offset: 5*h + 13*m},
		})
	}
	accounts := tdxAccounts(cfg)
	rail1, bike2, flight3, ev3 := accounts[0], accounts[0], accounts[0], accounts[0]
	switch len(accounts) {
	case 2:
		bike2, ev3 = accounts[1], accounts[1]
	case 3:
		bike2, flight3, ev3 = accounts[1], accounts[2], accounts[2]
	}
	if len(accounts) > 1 {
		slog.Info("TDX: splitting the pipelines across accounts", "accounts", len(accounts))
	}
	t := rail1
	reg = append(reg,
		scheduled{&rail.StationPipeline{TDX: t}, pipeline.Schedule{Every: 30 * 24 * h, Offset: 4*h + 50*m}},
		scheduled{&bike.StationPipeline{TDX: bike2}, pipeline.Schedule{Every: 30 * 24 * h, Offset: 4*h + 20*m}},
		scheduled{&aviation.RefPipeline{TDX: flight3}, pipeline.Schedule{Every: 30 * 24 * h, Offset: 4*h + 35*m}},
		scheduled{&ev.StationPipeline{TDX: ev3}, pipeline.Schedule{Every: 30 * 24 * h, Offset: 5*h + 5*m}},
		scheduled{&rail.AlertPipeline{TDX: t}, pipeline.Schedule{Every: 2 * h, Offset: 7 * m}},
		scheduled{&aviation.FlightPipeline{TDX: flight3}, pipeline.Schedule{Every: 3 * h, Offset: 2 * m}},
		scheduled{&rail.LivePipeline{TDX: t}, pipeline.Schedule{Every: h, Offset: 3 * m}},
		scheduled{&bike.AvailabilityPipeline{TDX: bike2}, pipeline.Schedule{Every: 12 * h, Offset: 8*h + 12*m}},
		scheduled{&ev.LivePipeline{TDX: ev3}, pipeline.Schedule{Every: 24 * h, Offset: 12*h + 22*m}},
		// 停車場與公車站牌幾乎不變，每月抓一次，各用一組金鑰
		scheduled{&transit.ParkingPipeline{TDX: bike2}, pipeline.Schedule{Every: 30 * 24 * h, Offset: 3*h + 40*m}},
		scheduled{&transit.BusStopPipeline{TDX: flight3}, pipeline.Schedule{Every: 30 * 24 * h, Offset: 3*h + 50*m}},
	)
	// OpenStreetMap 每種地點每 60 天抓一次，每種錯開 36 小時
	for i, k := range osm.Kinds {
		reg = append(reg, scheduled{&osm.Pipeline{URL: osm.DefaultURL, Kind: k},
			pipeline.Schedule{Every: 60 * 24 * h, Offset: time.Duration(i)*36*h + 4*h + 25*m}})
	}
	for i, p := range snapshot.All() {
		reg = append(reg, scheduled{p, pipeline.Schedule{Every: 30 * 24 * h, Offset: time.Duration(i)*h + 5*h + 5*m}})
	}
	for i, p := range geocloud.All(geocloud.DefaultBase) {
		reg = append(reg, scheduled{p, pipeline.Schedule{Every: 30 * 24 * h, Offset: time.Duration(i)*24*h + 9*h + 45*m}})
	}
	return reg
}

func tdxAccounts(cfg config.Config) []*tdx.Client {
	accounts := []*tdx.Client{tdx.NewClient(cfg.TdxClientID, cfg.TdxClientSecret)}
	for _, k := range [][2]string{{cfg.TdxClientID2, cfg.TdxClientSecret2}, {cfg.TdxClientID3, cfg.TdxClientSecret3}} {
		if k[0] != "" && k[1] != "" {
			accounts = append(accounts, tdx.NewClient(k[0], k[1]))
		}
	}
	return accounts
}

func pipelinesOf(reg []scheduled) []pipeline.Pipeline {
	out := make([]pipeline.Pipeline, len(reg))
	for i, s := range reg {
		out[i] = s.pipeline
	}
	return out
}

func newWorkerCmd(version string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "worker",
		Short: "Run the data pipelines on their schedules",
		Long: "Run every data pipeline once at start-up, then on its schedule, until stopped with Ctrl+C.\n" +
			"Use \"worker run <dataset>\" to run pipelines once, and \"worker list\" to see them.",
		PersistentPreRun: func(*cobra.Command, []string) {
			slog.SetDefault(slog.New(newLineHandler(os.Stderr)))
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			if err := cfg.RefuseShared("worker"); err != nil {
				return err
			}
			runner, closeDB, err := newRunner(cmd.Context(), version)
			if err != nil {
				return err
			}
			defer closeDB()

			reg := registry(cfg)
			if err := runner.RegisterDatasets(cmd.Context(), pipelinesOf(reg)); err != nil {
				return err
			}
			if cfg.MoenvAPIKey == "" {
				slog.Warn("MOENV_API_KEY is not set; the aqi_obs pipeline will report an error until it is")
			}
			if cfg.TdxClientID == "" || cfg.TdxClientSecret == "" {
				slog.Warn("TDX_CLIENT_ID or TDX_CLIENT_SECRET is not set; the rail and YouBike pipelines will report an error until they are")
			}
			if cfg.CwaAPIKey == "" {
				slog.Warn("CWA_API_KEY is not set; the earthquake and weather pipelines will report an error until it is")
			}

			var jobs []pipeline.Job
			for _, s := range reg {
				jobs = append(jobs, pipeline.PipelineJob(runner, s.pipeline, s.schedule))
			}
			jobs = append(jobs, maintenanceJobs(runner)...)
			if ga, err := gaClient(cmd.Context(), cfg); err != nil {
				return err
			} else if ga != nil {
				jobs = append(jobs, visitSyncJob(runner, ga))
			} else {
				slog.Warn("GA_PROPERTY_ID or GA_KEY_FILE is not set; past days keep the site's own visit counts")
			}
			if cfg.DownloadDir != "" {
				jobs = append(jobs, exportJobs(runner, cfg.DownloadDir, r2Client(cfg), opsAlert(cfg.OpsDiscordWebhook))...)
			} else {
				slog.Warn("DOWNLOAD_DIR is not set; monthly bulk files are not written")
			}

			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			slog.Info("worker started", "pipelines", len(reg))
			byID := map[string]pipeline.Pipeline{}
			for _, s := range reg {
				byID[s.pipeline.Dataset().ID] = s.pipeline
			}
			done := make(chan struct{})
			go func() {
				defer close(done)
				pipeline.ServeRequests(ctx, runner, byID, 2*time.Second, 4)
			}()
			(&pipeline.Worker{Jobs: jobs, Now: time.Now, Logger: slog.Default()}).Start(ctx)
			<-done
			slog.Info("worker stopped")
			return nil
		},
	}
	cmd.AddCommand(newWorkerRunCmd(version), newWorkerListCmd())
	return cmd
}

func exportJobs(r *pipeline.Runner, dir string, store *r2.Client, alert func(context.Context, string, string)) []pipeline.Job {
	e := &opendata.Exporter{Service: &opendata.Service{DB: r.DB}, Dir: dir, Now: time.Now, Logger: slog.Default()}
	if store != nil {
		e.Store = store
	}
	var mu sync.Mutex
	export := pipeline.Job{
		Name:     "export_downloads",
		Schedule: pipeline.Schedule{Every: 24 * time.Hour, Offset: 3*time.Hour + 30*time.Minute},
		Run: func(ctx context.Context) error {
			mu.Lock()
			defer mu.Unlock()
			res, err := e.Run(ctx)
			if res.Written > 0 {
				slog.Info("bulk files updated", "written", res.Written, "current", res.Current)
			}
			if err != nil && alert != nil {
				alert(ctx, "大量下載檔匯出或上傳失敗", err.Error())
			}
			return err
		},
	}
	if store == nil {
		return []pipeline.Job{export}
	}
	failing := false
	retry := pipeline.Job{
		Name:     "upload_downloads",
		Schedule: pipeline.Schedule{Every: 10 * time.Minute},
		Run: func(ctx context.Context) error {
			mu.Lock()
			defer mu.Unlock()
			_, err := e.UploadPending(ctx)
			if err != nil && !failing && alert != nil {
				alert(ctx, "大量下載檔上傳到 R2 失敗", err.Error())
			}
			failing = err != nil
			return err
		},
	}
	return []pipeline.Job{export, retry}
}

func gaClient(ctx context.Context, cfg config.Config) (*analytics.Client, error) {
	key := cfg.GAKeyFile
	if dir := os.Getenv("CREDENTIALS_DIRECTORY"); key != "" && dir != "" && !filepath.IsAbs(key) {
		key = filepath.Join(dir, key)
	}
	return analytics.New(ctx, cfg.GAPropertyID, key)
}

// visitSyncJob 每天 03:00 用 GA 的網頁瀏覽次數取代過去每天的計數，今天仍由網站自己即時累計
func visitSyncJob(r *pipeline.Runner, ga *analytics.Client) pipeline.Job {
	return pipeline.Job{
		Name:     "sync_site_visits",
		Schedule: pipeline.Schedule{Every: 24 * time.Hour, Offset: 3 * time.Hour},
		Run: func(ctx context.Context) error {
			n, err := analytics.Sync(ctx, r.DB, ga, time.Now())
			if n > 0 {
				slog.Info("site visits synced from GA", "days", n)
			}
			return err
		},
	}
}

func maintenanceJobs(r *pipeline.Runner) []pipeline.Job {
	return []pipeline.Job{
		{
			Name:     "mark_stale",
			Schedule: pipeline.Schedule{Every: 5 * time.Minute},
			Run: func(ctx context.Context) error {
				n, err := pipeline.MarkStale(ctx, r.DB)
				if n > 0 {
					slog.Warn("datasets marked stale", "count", n)
				}
				if err != nil {
					return err
				}
				released, err := pipeline.ReleaseOrphanRuns(ctx, r.DB)
				if released > 0 {
					slog.Warn("interrupted pipeline runs marked failed", "count", released)
				}
				return err
			},
		},
		{
			Name:     "purge_personal_data",
			Schedule: pipeline.Schedule{Every: 24 * time.Hour, Offset: 4 * time.Hour},
			Run: func(ctx context.Context) error {
				p, err := auth.Purge(ctx, r.DB, time.Now())
				if p.Sessions+p.AuditIPs+p.OAuthLogins+p.Audit+p.Runs+p.Clients > 0 {
					slog.Info("old records purged", "sessions", p.Sessions, "audit_ips", p.AuditIPs,
						"oauth_logins", p.OAuthLogins, "audit", p.Audit, "pipeline_runs", p.Runs,
						"deleted_clients", p.Clients)
				}
				return err
			},
		},
	}
}

func newWorkerRunCmd(version string) *cobra.Command {
	var all, force bool
	cmd := &cobra.Command{
		Use:   "run [dataset...]",
		Short: "Run pipelines once and exit",
		Example: "  dashboardtw worker run power_gen\n" +
			"  dashboardtw worker run --all",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			if err := cfg.RefuseShared("worker run"); err != nil {
				return err
			}
			reg := registry(cfg)
			byID := map[string]pipeline.Pipeline{}
			for _, s := range reg {
				byID[s.pipeline.Dataset().ID] = s.pipeline
			}

			if force && (all || len(args) != 1) {
				return fmt.Errorf("--force works with one dataset at a time")
			}

			var selected []pipeline.Pipeline
			switch {
			case all:
				selected = pipelinesOf(reg)
			case len(args) == 0:
				return fmt.Errorf("name at least one dataset, or use --all (see \"worker list\")")
			default:
				for _, id := range args {
					p, ok := byID[id]
					if !ok {
						return fmt.Errorf("unknown dataset %q (see \"worker list\")", id)
					}
					selected = append(selected, p)
				}
			}

			runner, closeDB, err := newRunner(cmd.Context(), version)
			if err != nil {
				return err
			}
			defer closeDB()
			runner.IgnoreGap = force
			if err := runner.RegisterDatasets(cmd.Context(), pipelinesOf(reg)); err != nil {
				return err
			}

			failed := 0
			for _, p := range selected {
				res, err := runner.Run(cmd.Context(), p)
				id := p.Dataset().ID
				if err != nil {
					failed++
					fmt.Fprintf(cmd.OutOrStdout(), "%-24s failed: %v\n", id, err)
					continue
				}
				fmt.Fprintf(cmd.OutOrStdout(), "%-24s fetched %d, inserted %d, warnings %d\n",
					id, res.RowsFetched, res.RowsInserted, len(res.Warnings))
				for _, w := range res.Warnings {
					fmt.Fprintf(cmd.OutOrStdout(), "    ! %s\n", w)
				}
			}
			if failed > 0 {
				return fmt.Errorf("%d of %d pipelines failed", failed, len(selected))
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&all, "all", false, "run every pipeline")
	cmd.Flags().BoolVar(&force, "force", false, "fetch one dataset even if it was fetched recently")
	return cmd
}

func newWorkerListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List the pipelines and their schedules",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			for _, s := range registry(cfg) {
				d := s.pipeline.Dataset()
				fmt.Fprintf(cmd.OutOrStdout(), "%-24s every %-8s +%-8s %s（%s）\n",
					d.ID, s.schedule.Every, s.schedule.Offset, d.Name, d.SourceAgency)
			}
			return nil
		},
	}
}

func newRunner(ctx context.Context, version string) (*pipeline.Runner, func(), error) {
	sqlDB, gdb, err := openDatabase(ctx)
	if err != nil {
		return nil, nil, err
	}
	r := &pipeline.Runner{
		DB:      sqlDB,
		Fetch:   pipeline.NewFetcher(version),
		Now:     time.Now,
		Logger:  slog.Default(),
		Timeout: 5 * time.Minute,
	}
	r.OnFinish = pipelineNotifier(sqlDB)
	return r, func() { _ = db.Close(gdb) }, nil
}
