package common_data

type DashFunUserFrom int

const (
	DF_UserFrom_TG         DashFunUserFrom = iota + 1 //telegram 用户
	DF_UserFrom_UserCenter                            //用户中心注册

	DF_UserFrom_Kol = 99999 //为kol推广使用的用户，不能登陆，只能用来推广
)

// DashFunUser user data db
type DashFunUser struct {
	Id            string            `json:"id" bson:"_id"`                        //全局userId
	DisplayName   string            `json:"display_name" bson:"display_name"`     //显示名称
	UserName      string            `json:"user_name" bson:"user_name"`           //用户名
	AvatarUrl     string            `json:"avatar_url" bson:"avatar_url"`         //avatar地址
	From          DashFunUserFrom   `json:"from" bson:"from"`                     //用户来源, 这个是首次注册来源
	CreateDate    int64             `json:"create_date" bson:"create_date"`       //创建时间
	LoginTime     int64             `json:"login_time" bson:"login_time"`         //登录时间
	LogoffTime    int64             `json:"logoff_time" bson:"logoff_time"`       //登出时间
	WalletAddress map[string]string `json:"wallet_address" bson:"wallet_address"` //钱包地址 key=网络，value=地址
	ReferrerId    string            `json:"referrer_id" bson:"referrer_id"`       //推荐人id
}

// DashFunChannelInfo 用户渠道信息
type DashFunChannelInfo struct {
	Id        string          `json:"id" bson:"_id"`                //用户Id
	ChannelId string          `json:"channel_id" bson:"channel_id"` //渠道id
	From      DashFunUserFrom `json:"from" bson:"from"`             //用户来源
	AuthData  string          `json:"auth_data" bson:"auth_data"`   //渠道认证数据
}
