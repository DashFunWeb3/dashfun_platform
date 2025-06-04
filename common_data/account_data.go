package common_data

type DashFunAccountStatus int

const (
	DashFunAccountStatusUnvalidated DashFunAccountStatus = iota //未验证
	DashFunAccountStatusNormal                                  //正常
	DashFunAccountStatusFrozen                                  //冻结
	DashFunAccountStatusDeleted                                 //删除
)

type DashFunAccountType int

const (
	DashFunAccountTypeEmail    DashFunAccountType = iota + 1 //邮箱
	DashFunAccountTypeTelegram                               //telegram
	DashFunAccountTypeAppleId
)

type DashFunAccount struct {
	Id          string               `json:"id" bson:"_id"`                    //账号Id
	Type        DashFunAccountType   `json:"type" bson:"type"`                 //账号类型，默认是email
	Username    string               `json:"username" bson:"username"`         //账号名称
	Password    string               `json:"password" bson:"password"`         //账号密码
	Email       string               `json:"email" bson:"email"`               //邮箱
	CreateTime  int64                `json:"create_time" bson:"create_time"`   //创建时间
	Status      DashFunAccountStatus `json:"status" bson:"status"`             //账号状态
	DisplayName string               `json:"display_name" bson:"display_name"` //显示名称
}

type ResetPasswordRequest struct {
	Username string `json:"username" bson:"username"`
	Token    string `json:"token" bson:"token"`
}
