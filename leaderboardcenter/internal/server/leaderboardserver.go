package server

import (
	"context"
	"errors"
	"github.com/dashfun_web3/api_proto"
	"github.com/dashfun_web3/api_proto/gen/common"
	"github.com/dashfun_web3/common/apperrors"
	"github.com/dashfun_web3/common_data"
	"leaderboardcenter/internal/service"
)
import leaderboardV1 "github.com/dashfun_web3/api_proto/gen/leaderboardservice/v1"

type LeaderboardServer struct {
	leaderboardV1.UnimplementedLeaderboardServiceServer
	leaderboardService *service.LeaderboardService
}

func NewLeaderboardServer(leaderboardService *service.LeaderboardService) *LeaderboardServer {
	return &LeaderboardServer{
		leaderboardService: leaderboardService,
	}
}

func (l *LeaderboardServer) CreateLeaderboardNX(ctx context.Context, req *leaderboardV1.CreateLeaderboardNXRequest) (*leaderboardV1.CreateLeaderboardNXResponse, error) {
	result, err := l.leaderboardService.CreateLeaderboardNX(req.Name, req.GameId, common_data.LeaderboardPeriodType(req.PeriodType), req.ScoreType)
	lb := api_proto.LeaderboardToPb(result)

	resp := &leaderboardV1.CreateLeaderboardNXResponse{
		Leaderboard: lb,
		IsNew:       true,
	}
	if errors.Is(err, apperrors.ErrLeaderboardExisted) {
		resp.IsNew = false
	}

	return resp, nil
}

func (l *LeaderboardServer) UserScoreChanged(ctx context.Context, req *leaderboardV1.UserScoreChangedRequest) (*leaderboardV1.UserScoreChangedResponse, error) {
	result, err := l.leaderboardService.UserScoreChanged(req.UserId, req.ScoreDelta, req.ScoreType)
	if err != nil {
		return nil, err
	}

	scores := make([]*common.LeaderboardRankDataPb, 0)
	for id, data := range result {
		rank := api_proto.LeaderboardRankToPb(id, data)
		scores = append(scores, rank)
	}
	return &leaderboardV1.UserScoreChangedResponse{
		RankData: scores,
	}, nil
}

func (l *LeaderboardServer) UserScoreUpdated(ctx context.Context, req *leaderboardV1.UserScoreUpdatedRequest) (*leaderboardV1.UserScoreUpdatedResponse, error) {
	result, err := l.leaderboardService.UserScoreUpdated(req.UserId, req.Score, req.ScoreType)
	if err != nil {
		return nil, err
	}

	scores := make([]*common.LeaderboardRankDataPb, 0)
	for id, data := range result {
		rank := api_proto.LeaderboardRankToPb(id, data)
		scores = append(scores, rank)
	}
	return &leaderboardV1.UserScoreUpdatedResponse{
		RankData: scores,
	}, nil
}

func (l *LeaderboardServer) GetLeaderboard(ctx context.Context, req *leaderboardV1.GetLeaderboardRequest) (*leaderboardV1.GetLeaderboardResponse, error) {
	var lb *common_data.LeaderboardData
	var err error
	if req.LeaderboardId != "" {
		lb, err = l.leaderboardService.GetLeaderboardById(req.LeaderboardId)
	} else {
		lb, err = l.leaderboardService.GetLeaderboardByName(req.LeaderboardName)
	}

	if err != nil {
		return nil, err
	}

	return &leaderboardV1.GetLeaderboardResponse{
		Leaderboard: api_proto.LeaderboardToPb(lb),
	}, nil

}

func (l *LeaderboardServer) GetLeaderboardTopN(ctx context.Context, req *leaderboardV1.GetLeaderboardTopNRequest) (*leaderboardV1.GetLeaderboardTopNResponse, error) {
	list, err := l.leaderboardService.GetLeaderboardList(req.UserId, req.LeaderboardId, req.N)
	if err != nil {
		return nil, err
	}
	scores := make([]*common.LeaderboardRankDataPb, 0)
	for _, data := range list {
		rank := api_proto.LeaderboardRankToPb(req.LeaderboardId, data)
		scores = append(scores, rank)
	}
	return &leaderboardV1.GetLeaderboardTopNResponse{
		RankData: scores,
	}, nil
}
