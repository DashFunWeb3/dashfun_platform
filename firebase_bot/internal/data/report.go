package data

type BotReportData struct {
	BotId          string `json:"id" bson:"_id"`                            //bot的唯一标识
	BatchId        string `json:"batchId" bson:"batchId"`                   //批次id
	IpAddr         string `json:"ip_addr" bson:"ip_addr"`                   //bot服务器Ip
	Percent        int    `json:"percent" bson:"percent"`                   //bot负担整体mau的百分比
	RunningHours   int    `json:"running_hours" bson:"running_hours"`       //bot运行时长，单位小时
	Total          int    `json:"total" bson:"total"`                       //bot新用户总目标量
	TotalDone      int    `json:"total_done" bson:"total_done"`             //bot新用户总完成量
	Day            int    `json:"day" bson:"day"`                           //bot当前运行天数 1开始
	Hour           int    `json:"hours" bson:"hours"`                       //bot当前运行小时 1开始
	DayTarget      int    `json:"day_target" bson:"day_target"`             //bot当天目标量
	DayDone        int    `json:"day_done" bson:"day_done"`                 //bot当天完成量
	LastReportTime int64  `json:"last_report_time" bson:"last_report_time"` // bot最后上报时间
}
