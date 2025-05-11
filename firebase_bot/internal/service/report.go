package service

import (
	"bytes"
	"encoding/json"
	"firebase_bot/internal/conf"
	"firebase_bot/internal/data"
	"firebase_bot/internal/repo"
	"fmt"
	"github.com/dashfun_web3/common/tools"
	"github.com/dashfun_web3/common/web"
	"github.com/gomarkdown/markdown"
	"go.uber.org/zap"
	"log"
	"net/http"
	"time"
)

// ReportServer 数据上报服务器，用于统一查看运行中bot的状态
type ReportServer struct {
	runPort    int
	webService *web.Service
	repo       repo.ReportRepo
	scheduler  *tools.Scheduler
}

func NewReportServer(port int, repo repo.ReportRepo, scheduler *tools.Scheduler) *ReportServer {
	s := &ReportServer{
		runPort:   port,
		repo:      repo,
		scheduler: scheduler,
	}
	s.init()
	return s
}

func (s *ReportServer) init() {
	s.webService = web.NewWebService()
	//register apis
	RegisterBotApi(s.webService, s)
}

func (s *ReportServer) OnBotReport(report *data.BotReportData) error {
	report.LastReportTime = time.Now().UnixMilli()
	err := s.repo.SaveOrUpdate(report)
	zap.S().Infow("receive bot report", "report", report)
	return err
}

func (s *ReportServer) GetReportHtml() []byte {
	bots, err := s.repo.GetAllRecords()
	if err != nil {
		zap.S().Errorw("ReportServer GetReportHtml error", "error", err)
		return nil
	}

	style := `
<style>
	table {
		width: auto;
		min-width:600px;
	}
	th, td {
		padding: 8px;
	}
	tr:nth-child(even) {
		background-color: #f2f2f2;
	}
</style>
`

	str := fmt.Sprintf("## Bot List\n\n")
	str += fmt.Sprintf("| BotId | BatchId | 全局分摊比例 | 运行时长 | 当日完成情况 | 总体完成情况 | 状态 \n")
	str += fmt.Sprintf("| --- | --- | :---: | :---: | :---: | :---: | :---: \n")

	t := time.Now().UnixMilli()

	totalDayTarget := 0
	totalDayDone := 0
	totalPercent := 0
	totalTarget := 0
	totalDone := 0

	for _, bot := range bots {
		status := "<font color='green'>**运行中**</font>"
		if bot.Day < 0 {
			status = "**未开始**"
		} else if bot.LastReportTime < t-1000*60*1 {
			status = "<font color='red'> **未上报** </font>"
		}

		totalDayTarget += bot.DayTarget
		totalDayDone += bot.DayDone
		totalPercent += bot.Percent
		totalTarget += bot.Total
		totalDone += bot.TotalDone

		runningDay := 0
		runningHour := 0
		if bot.Day > 0 {
			runningDay = bot.Day
			runningHour = bot.Hour
		}

		str += fmt.Sprintf("| %s | %s | %d%% | 第%d天 %d点 | %d/%d | %d/%d | %s \n", bot.BotId, bot.BatchId, bot.Percent, runningDay, runningHour, bot.DayDone, bot.DayTarget, bot.TotalDone, bot.Total, status)
	}

	str += fmt.Sprintf("| %s | %s | %d%% |  | %d/%d | %d/%d |  \n", "**Total**", "", totalPercent, totalDayDone, totalDayTarget, totalDone, totalTarget)

	htmlContent := markdown.ToHTML([]byte(str), nil, nil)

	fullPage := `<!DOCTYPE html>
<html><head>
<meta charset="utf-8">
<meta http-equiv="refresh" content="10">
<title>Markdown Page</title>
` + style + `
</head><body>
` + string(htmlContent) + `
</body></html>`

	return []byte(fullPage)
}

func (s *ReportServer) Run() {
	go func() {
		err := s.webService.Run(s.runPort)
		if err != nil {
			log.Fatalf("ReportServer.Run err: %v", err)
		}
	}()
}

type ReportClient struct {
	reportServerUrl string // 上报服务器地址
	clientKey       string // 上报密钥
	scheduler       *tools.Scheduler
	recordService   *RecordService
}

func NewReportClient(serverUrl, clientKey string, scheduler *tools.Scheduler, recordService *RecordService) *ReportClient {
	return &ReportClient{
		reportServerUrl: serverUrl,
		clientKey:       clientKey,
		scheduler:       scheduler,
		recordService:   recordService,
	}
}

func (c *ReportClient) Run() {
	//定时上报
	c.scheduler.Add("bot_client_report", time.Second*10, func() {
		//上报数据
		c.botReport()
	})
}

func (c *ReportClient) botReport() {
	rCfg := conf.LC().ReportConfig
	bCfg := conf.LC().BotConfig
	data := &data.BotReportData{
		BotId:        bCfg.Id,
		BatchId:      bCfg.BatchId(),
		Percent:      c.recordService.getTargetPercent(),
		RunningHours: c.recordService.GetRefreshHours(),
		Total:        c.recordService.GetTotalTarget(),
		TotalDone:    c.recordService.GetTotalCount(),
		Day:          c.recordService.GetRefreshDays(),
		Hour:         c.recordService.GetCurrHour(),
		DayTarget:    c.recordService.GetTodaysTarget(),
		DayDone:      c.recordService.GetTodaysCount(),
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		zap.S().Errorw("ReportClient botReport json marshal error", "error", err)
		return
	}

	url := rCfg.ReportUrl

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		zap.S().Errorw("ReportClient botReport http.NewRequest error", "error", err)
		return
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("client_key", c.clientKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		zap.S().Errorw("ReportClient botReport http.Do error", "error", err)
		return
	}
	defer resp.Body.Close()

}

type ReportService struct {
	reportClient *ReportClient
	reportServer *ReportServer
}

func NewReportService(repo repo.ReportRepo, scheduler *tools.Scheduler, recordService *RecordService) *ReportService {
	cfg := conf.LC().ReportConfig
	return &ReportService{
		reportClient: NewReportClient(cfg.ReportUrl, cfg.ClientKey, scheduler, recordService),
		reportServer: NewReportServer(cfg.ServerPort, repo, scheduler),
	}
}

func (s *ReportService) Run() {
	cfg := conf.LC().ReportConfig

	if cfg.Mode == conf.ReportModeClient || cfg.Mode == conf.ReportModeBoth {
		//run client
		s.reportClient.Run()
	}

	if cfg.Mode == conf.ReportModeServer || cfg.Mode == conf.ReportModeBoth {
		s.reportServer.Run()
	}
}
