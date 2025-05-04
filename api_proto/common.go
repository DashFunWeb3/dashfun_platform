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

//func PbToDashFunUser(pb *common.DashFunUserPb) *common_data.DashFunUser {
//	return &common_data.DashFunUser{
//		Id:            pb.UserId,
//		DisplayName:   pb.DisplayName,
//		UserName:      pb.Username,
//		From:          common_data.DashFunUserFrom(pb.From),
//		CreateDate:    pb.CreateDate,
//		LoginTime:     pb.LoginTime,
//		LogoffTime:    pb.LogoffTime,
//		ReferrerId:    pb.ReferrerId,
//		WalletAddress: pb.WalletAddress,
//	}
//}

func LeaderboardToPb(lb *common_data.LeaderboardData) *common.LeaderboardDataPb {
	return &common.LeaderboardDataPb{
		LeaderboardId: lb.Id,
		Name:          lb.Name,
		GameId:        lb.GameId,
		PeriodType:    int32(lb.PeriodType),
		ScoreType:     lb.ScoreType,
		InitTime:      lb.InitTime,
		ResetTime:     lb.ResetTime,
		Status:        int32(lb.Status),
	}
}

//func PbToLeaderboard(pb *common.LeaderboardDataPb) *common_data.LeaderboardData {
//	return &common_data.LeaderboardData{
//		Id:         pb.LeaderboardId,
//		Name:       pb.Name,
//		GameId:     pb.GameId,
//		PeriodType: common_data.LeaderboardPeriodType(pb.PeriodType),
//		ScoreType:  pb.ScoreType,
//		InitTime:   pb.InitTime,
//		ResetTime:  pb.ResetTime,
//		Status:     common_data.LeaderboardStatus(pb.Status),
//	}
//}

func LeaderboardRankToPb(leaderboardId string, rank *common_data.LeaderboardRankData) *common.LeaderboardRankDataPb {
	return &common.LeaderboardRankDataPb{
		UserId:        rank.UserId,
		Rank:          rank.Rank,
		Score:         rank.Score,
		LeaderboardId: leaderboardId,
	}
}

//func PbToLeaderboardRank(pb *common.LeaderboardRankDataPb) (*common_data.LeaderboardRankData, string) {
//	return &common_data.LeaderboardRankData{
//		UserId: pb.UserId,
//		Rank:   pb.Rank,
//		Score:  pb.Score,
//	}, pb.LeaderboardId
//}
