package api_proto

import (
	"github.com/dashfun_web3/api_proto/gen/common"
	"github.com/dashfun_web3/common_data"
)

func DashFunUserToPb(user *common_data.DashFunUser, isNewCreated bool) *common.DashFunUserPb {
	return &common.DashFunUserPb{
		UserId:        user.Id,
		DisplayName:   user.DisplayName,
		Username:      user.UserName,
		From:          int32(user.From),
		CreateDate:    user.CreateDate,
		LoginTime:     user.LoginTime,
		LogoffTime:    user.LogoffTime,
		ReferrerId:    user.ReferrerId,
		WalletAddress: user.WalletAddress,
		NewCreated:    isNewCreated,
	}
}
func PbToDashFunUser(pb *common.DashFunUserPb) *common_data.DashFunUser {
	return &common_data.DashFunUser{
		Id:            pb.UserId,
		DisplayName:   pb.DisplayName,
		UserName:      pb.Username,
		From:          common_data.DashFunUserFrom(pb.From),
		CreateDate:    pb.CreateDate,
		LoginTime:     pb.LoginTime,
		LogoffTime:    pb.LogoffTime,
		ReferrerId:    pb.ReferrerId,
		WalletAddress: pb.WalletAddress,
	}
}
