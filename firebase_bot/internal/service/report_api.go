package service

import (
	"firebase_bot/internal/conf"
	"firebase_bot/internal/data"
	"github.com/dashfun_web3/common/web"
	"github.com/gin-gonic/gin"
	"net/http"
)

type ReportApi struct {
	reportServer *ReportServer
}

func (r *ReportApi) apiBotReport(ctx *gin.Context) {
	req := &data.BotReportData{}
	err := ctx.ShouldBindBodyWithJSON(req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
	req.IpAddr = ctx.ClientIP()
	err = r.reportServer.OnBotReport(req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
}

func (r *ReportApi) apiBotGetReport(c *gin.Context) {
	html := r.reportServer.GetReportHtml()
	if html == nil {
		html = []byte("<h1>no report</h1>")
	}
	c.Header("Content-Disposition", "inline; filename=report.html")
	c.Data(200, "text/html; charset=utf-8", html)
}

const ApiModuleBot = "bot"

func RegisterBotApi(webService *web.Service, reportServer *ReportServer) {
	api := &ReportApi{
		reportServer: reportServer,
	}
	webService.RegisterApi(ApiModuleBot, web.POST, "report", apiCheckAuthorizeWrapper(api.apiBotReport))
	webService.RegisterApi(ApiModuleBot, web.GET, "report", apiCheckAuthorizeWrapper(api.apiBotGetReport))
}

func apiCheckAuthorizeWrapper(handler func(c *gin.Context)) func(c *gin.Context) {
	return func(c *gin.Context) {
		cfg := conf.LC().ReportConfig

		needKey := true

		if c.ClientIP() == "127.0.0.1" || c.ClientIP() == "::1" {
			needKey = false
		}

		if needKey {
			for _, s := range cfg.IpWhitelist {
				if s == c.ClientIP() {
					needKey = false
					break
				}
			}
		}

		clientKey := c.GetHeader("client_key")
		if needKey && clientKey != cfg.ClientKey {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		if handler != nil {
			handler(c)
		}
	}
}
