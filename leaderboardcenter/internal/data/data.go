package data

type LeaderboardPeriodType int32

const (
	LeaderboardPeriod_Forever LeaderboardPeriodType = iota + 1 //永久榜
	LeaderboardPeriod_Daily                                    //日榜
	LeaderboardPeriod_Weekly                                   //周榜
	LeaderboardPeriod_Monthly                                  //月榜
	LeaderboardPeriod_Yearly                                   //年榜
)

type LeaderboardData struct {
	Id         string                `json:"id" bson:"_id"`                //排行榜ID
	Name       string                `json:"name" bson:"name"`             //排行榜名称
	GameId     string                `json:"game_id" bson:"game_id"`       //绑定的游戏ID，空或者DashFun表示DashFun平台
	PeriodType LeaderboardPeriodType `json:"type" bson:"type"`             //排行榜周期类型
	ScoreType  string                `json:"score_type" bson:"score_type"` //排行榜分数类型，由使用者定义，当上报分数给Leaderboard时，会更新所有匹配这个ScoreType的排行榜
	ResetTime  int64                 `json:"reset_time" bson:"reset_time"` //排行榜重置时间，Unix时间戳，单位秒，永久类型为0
}

// LeaderboardScore 用户排行榜分数，主要用于Redis的恢复
type LeaderboardScore struct {
	UserId        string `json:"user_id" bson:"_id"`                   //用户ID
	LeaderboardId string `json:"leaderboard_id" bson:"leaderboard_id"` //排行榜ID
	Score         int64  `json:"score" bson:"score"`                   //用户分数
}
