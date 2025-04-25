package repo

import "github.com/dashfun_web3/common_data"

type UserRepo interface {
	GetUserById(userId string) (*common_data.DashFunUser, error)
	//GetUserByChannelId(channelId string) (*common_data.DashFunUser, error)
	SaveOrUpdate(user *common_data.DashFunUser) (*common_data.DashFunUser, error)
	// GetUsersFrom 根据from获取所有的用户信息，后台使用
	GetUsersFrom(from common_data.DashFunUserFrom) ([]*common_data.DashFunUser, error)
}

// UserChannelRepo 用户渠道信息映射表，多个渠道可能对应一个用户
type UserChannelRepo interface {
	GetByChannelId(channelId string) (*common_data.DashFunChannelInfo, error)                          // GetByChannelId 根据渠道ID获取用户信息
	GetUserAllChannelInfo(userId string) ([]*common_data.DashFunChannelInfo, error)                    // GetUserAllChannelInfo 获取用户所有渠道信息
	SaveOrUpdate(channelInfo *common_data.DashFunChannelInfo) (*common_data.DashFunChannelInfo, error) // SaveOrUpdate 保存或更新用户渠道信息
}
