package service

import (
	"errors"
	"github.com/dashfun_web3/common/apperrors"
	"github.com/dashfun_web3/common/snowflake"
	"github.com/dashfun_web3/common_data"
	"github.com/dashfun_web3/usercenter/internal/conf"
	"github.com/dashfun_web3/usercenter/internal/data"
	"github.com/dashfun_web3/usercenter/internal/events"
	"github.com/dashfun_web3/usercenter/internal/repo"
	"github.com/dashfun_web3/usercenter/internal/service/channel_processor"
	"go.uber.org/zap"
	"strconv"
	"time"
)

type UserService struct {
	userRepo        repo.UserRepo
	userChannelRepo repo.UserChannelRepo
	session         *SessionService
	avatarService   *AvatarService
	idGen           *snowflake.Worker
	processors      map[common_data.DashFunUserFrom]channel_processor.ChannelProcessor
}

func NewUserService(userRepo repo.UserRepo, userChannelRepo repo.UserChannelRepo, sessionService *SessionService, avatarService *AvatarService) *UserService {
	s := &UserService{userRepo: userRepo, session: sessionService, userChannelRepo: userChannelRepo, avatarService: avatarService}
	s.processors = make(map[common_data.DashFunUserFrom]channel_processor.ChannelProcessor)
	s.idGen = snowflake.Must(snowflake.GetWorker(common_data.WorkerUserId))

	// init channel processors
	tgProcessor := channel_processor.TGChannelProcessor{}
	s.processors[common_data.DF_UserFrom_TG] = &tgProcessor
	return s
}

func (u *UserService) newUserId() string {
	id := u.idGen.NextId()
	return "Ur" + strconv.FormatInt(id, 36)
}

func (u *UserService) getReferrerUser(referrerId string) *common_data.DashFunUser {
	var referrer *common_data.DashFunUser
	var err error
	if referrerId != "" {
		referrer, err = u.GetDashFunUser(referrerId)
		if err != nil || referrer == nil {
			referrerId = ""
		}
	} else {
		referrer = nil
	}
	return referrer
}

func (u *UserService) loginUser(channelInfo data.ChannelInfo) (*common_data.DashFunUser, bool, error) {
	ci, err := u.userChannelRepo.GetByChannelId(channelInfo.GetChannelId())
	if err != nil && !errors.Is(err, apperrors.ErrChannelInfoNotFound) {
		return nil, false, err
	}

	var user *common_data.DashFunUser
	newCreate := false
	if ci == nil {
		//create new user
		user = &common_data.DashFunUser{
			Id:          u.newUserId(),
			DisplayName: channelInfo.GetDisplayName(),
			UserName:    channelInfo.GetUsername(),
			AvatarUrl:   "",
			From:        channelInfo.GetFrom(),
			CreateDate:  time.Now().UnixMilli(),
			LoginTime:   time.Now().UnixMilli(),
			LogoffTime:  0,
		}
		_, err = u.userRepo.SaveOrUpdate(user)
		newCreate = true
		if err != nil {
			zap.S().Errorw("save user error", "user", user, "err", err)
			return nil, false, err
		}

		//save channel info
		ci = &common_data.DashFunChannelInfo{
			Id:        user.Id,
			ChannelId: channelInfo.GetChannelId(),
			From:      channelInfo.GetFrom(),
			AuthData:  channelInfo.GetAuthData(),
		}
		_, errc := u.userChannelRepo.SaveOrUpdate(ci)

		if errc != nil {
			zap.S().Errorw("save channel info error", "channelInfo", ci, "err", errc)
			return nil, false, errc
		}
		zap.S().Debugw("User Created", "user", user)

	} else {
		//用户已存在，更新
		user, err = u.GetDashFunUser(ci.Id)
		if err != nil {
			return nil, false, err
		}
		user.LoginTime = time.Now().UnixMilli()
		//update display name
		user.DisplayName = channelInfo.GetDisplayName()
		user.UserName = channelInfo.GetUsername()
	}
	return user, newCreate, nil
}

func (u *UserService) RequestUserId() string {
	return u.newUserId()
}

func (u *UserService) ProcessAuth(from common_data.DashFunUserFrom, authData string) (data.ChannelInfo, error) {
	processor, ok := u.processors[from]
	if !ok {
		return nil, apperrors.ErrUnknownChannel
	}

	// 处理渠道信息
	channelInfo, err := processor.Process(authData, 0)
	if err != nil {
		return nil, err
	}
	return channelInfo, nil
}

// UserLogin 用户登录逻辑，根据来源渠道进行处理
func (u *UserService) UserLogin(from common_data.DashFunUserFrom, authData, referrerId string) (*data.UserSession, error) {
	channelInfo, err := u.ProcessAuth(from, authData)
	if err != nil {
		return nil, err
	}

	// 检查用户是否已经登录(可能通过别的渠道登录过)
	session := u.session.GetSessionByChannelId(channelInfo.GetChannelId())
	var user *common_data.DashFunUser
	var newCreate = false
	if session != nil {
		//用户已经通过该渠道登录登录，更新登录信息
		session.UpdateLoginInfo(channelInfo)
		user = session.User
	} else {
		//用户登录，创建session
		user, newCreate, err = u.loginUser(channelInfo)
		if err != nil {
			return nil, err
		}
		session = u.session.CreateSession(user, channelInfo)
	}

	// get referrer
	referrer := u.getReferrerUser(referrerId)
	if referrerId != "" && user.Id != referrerId {
		//check referrer
		if user.ReferrerId == "" {
			//用户没有推荐人，设置推荐人 (由于用户可被多次邀请，此处只是记录首次邀请人id)
			user.ReferrerId = referrerId
		}
		events.UserReferrerEvents.Emit(&events.UserReferrerEvent{
			User:        user,
			Referrer:    referrer,
			IsNewCreate: newCreate,
		})
	}

	_, err = u.userRepo.SaveOrUpdate(user)
	if err != nil {
		zap.S().Errorw("save user error", "user", user, "err", err)
		return nil, err
	}

	u.avatarService.UpdateUserAvatarIfNotExist(user.Id, channelInfo.GetAvatar())

	events.UserLoginEvents.Emit(session)

	zap.S().Infow("User from Telegram Login Successful", "userId", user.Id, "tgUserId", channelInfo.GetChannelId(), "name", user.UserName)

	if !conf.LC().EnvCfg.IsProd() {
		zap.S().Infow("user login debug", "channelId", channelInfo.GetChannelId(), "from", from, "authData", channelInfo.GetAuthData())
	}

	return session, nil
}

func (u *UserService) UserHeartbeat(from common_data.DashFunUserFrom, authData string) error {
	channelInfo, err := u.ProcessAuth(from, authData)
	if err != nil {
		return err
	}

	session := u.session.GetSessionByChannelId(channelInfo.GetChannelId())
	if session == nil {
		return apperrors.ErrUserNotFound
	}

	err = session.UpdateHeartbeat(channelInfo)
	if err != nil {
		return err
	}

	return nil
}

// GetDashFunUser 根据用户id获取用户信息
// 先从在线用户中查找，不存在，则从redis中查找，再不存在则从数据库中查找
func (u *UserService) GetDashFunUser(userId string) (*common_data.DashFunUser, error) {
	session := u.session.GetSession(userId)
	var user *common_data.DashFunUser
	if session == nil {
		//TODO session不存在，到redis中查找
		ul, err := u.userRepo.GetUserById(userId)
		if err != nil && !errors.Is(err, apperrors.ErrUserNotFound) {
			return nil, err
		}
		user = ul
	} else {
		user = session.User
	}
	if user == nil {
		zap.S().Errorw("User Not Found By UserId", "userId", userId)
		return nil, apperrors.ErrUserNotFound
	}

	return user, nil
}

// GetUserByAuthData 根据用户授权数据获取用户信息
func (u *UserService) GetUserByAuthData(from common_data.DashFunUserFrom, authData string) (*common_data.DashFunUser, error) {
	channelInfo, err := u.ProcessAuth(from, authData)
	if err != nil {
		return nil, err
	}

	session := u.session.GetSessionByChannelId(channelInfo.GetChannelId())
	if session != nil {
		return session.User, nil
	}

	return nil, nil
}
