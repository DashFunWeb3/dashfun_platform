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
	accountService  *AccountService
	idGen           *snowflake.Worker
	processors      map[common_data.DashFunUserFrom]channel_processor.ChannelProcessor
}

func NewUserService(userRepo repo.UserRepo, userChannelRepo repo.UserChannelRepo, sessionService *SessionService, avatarService *AvatarService, accountService *AccountService) *UserService {
	s := &UserService{userRepo: userRepo, session: sessionService, userChannelRepo: userChannelRepo, avatarService: avatarService, accountService: accountService}
	s.processors = make(map[common_data.DashFunUserFrom]channel_processor.ChannelProcessor)
	s.idGen = snowflake.Must(snowflake.GetWorker(common_data.WorkerUserId))

	// init channel processors
	tgProcessor := channel_processor.TGChannelProcessor{}
	ducProcessor := channel_processor.DUCChannelProcessor{}
	s.processors[common_data.DF_UserFrom_TG] = &tgProcessor
	s.processors[common_data.DF_UserFrom_UserCenter] = &ducProcessor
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

func (u *UserService) loginUser(channelInfo data.ChannelInfo, autoCreate bool) (*common_data.DashFunUser, bool, error) {
	ci, err := u.userChannelRepo.GetByChannelId(channelInfo.GetChannelId())
	if err != nil && !errors.Is(err, apperrors.ErrChannelInfoNotFound) {
		return nil, false, err
	}

	var user *common_data.DashFunUser
	newCreate := false
	if ci == nil {
		if !autoCreate {
			return nil, false, apperrors.ErrUserNotFound
		}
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
// return session, 是否新创建的用户，error
func (u *UserService) UserLogin(from common_data.DashFunUserFrom, authData, referrerId string, autoCreate bool) (*common_data.DashFunUser, data.ChannelInfo, bool, error) {
	channelInfo, err := u.ProcessAuth(from, authData)
	if err != nil {
		return nil, nil, false, err
	}

	// 检查用户是否已经登录(可能通过别的渠道登录过)
	session := u.session.GetSessionByChannelId(channelInfo.GetChannelId(), true)
	var user *common_data.DashFunUser
	var newCreate = false
	if session != nil {
		//用户已经通过该渠道登录登录，更新登录信息
		session.UpdateLoginInfo(channelInfo)
		user = session.User
		//save channel info
		ci := &common_data.DashFunChannelInfo{
			Id:        user.Id,
			ChannelId: channelInfo.GetChannelId(),
			From:      channelInfo.GetFrom(),
			AuthData:  channelInfo.GetAuthData(),
		}
		u.userChannelRepo.SaveOrUpdate(ci)
	} else {
		//用户登录，创建session
		user, newCreate, err = u.loginUser(channelInfo, autoCreate)
		if err != nil {
			return nil, nil, false, err
		}
		session = u.session.CreateOrUpdateSession(user, channelInfo)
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
		return nil, nil, false, err
	}

	u.avatarService.UpdateUserAvatarIfNotExist(user.Id, channelInfo.GetAvatar())

	events.UserLoginEvents.Emit(session)

	zap.S().Infow("User from Telegram Login Successful", "userId", user.Id, "tgUserId", channelInfo.GetChannelId(), "name", user.UserName)

	if !conf.LC().EnvCfg.IsProd() {
		zap.S().Infow("user login debug", "channelId", channelInfo.GetChannelId(), "from", from, "authData", channelInfo.GetAuthData())
	}

	return user, channelInfo, newCreate, nil
}

// CreateUser 主动创建用户，只用于创建推广账号使用，from必须大于等于DF_UserFrom_Kol
func (u *UserService) CreateUser(from common_data.DashFunUserFrom, username string) (*common_data.DashFunUser, error) {
	if from < common_data.DF_UserFrom_Kol {
		return nil, apperrors.ErrUserCannotCreateOnChannel
	}
	user := &common_data.DashFunUser{
		Id:          u.newUserId(),
		DisplayName: username,
		UserName:    username,
		AvatarUrl:   "",
		From:        from,
		CreateDate:  time.Now().UnixMilli(),
		LoginTime:   time.Now().UnixMilli(),
		LogoffTime:  0,
	}
	_, err := u.userRepo.SaveOrUpdate(user)
	if err != nil {
		zap.S().Errorw("create user error", "from", from, "username", username, "err", err)
		return nil, err
	}
	return user, nil
}

// GetUsersFrom 根据来源获取用户列表，只能获取from >= DF_UserFrom_Kol的用户
func (u *UserService) GetUsersFrom(from common_data.DashFunUserFrom) ([]*common_data.DashFunUser, error) {
	if from < common_data.DF_UserFrom_Kol {
		return nil, apperrors.ErrUserCannotCreateOnChannel
	}
	users, err := u.userRepo.GetUsersFrom(from)
	if err != nil {
		zap.S().Errorw("get users from error", "from", from, "err", err)
		return nil, err
	}
	return users, nil
}
func (u *UserService) UserHeartbeat(from common_data.DashFunUserFrom, authData string) error {
	channelInfo, err := u.ProcessAuth(from, authData)
	if err != nil {
		return err
	}

	session := u.session.GetSessionByChannelId(channelInfo.GetChannelId(), true)
	if session == nil {
		return apperrors.ErrUserNotFound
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

func (u *UserService) GetUserChannelId(userId string, from common_data.DashFunUserFrom) (string, error) {
	session := u.session.GetSession(userId)

	if session != nil {
		loginInfo := session.GetLoginInfoByFrom(from)
		if loginInfo != nil {
			return loginInfo.ChannelInfo.GetChannelId(), nil
		}
	}

	infos, err := u.userChannelRepo.GetUserAllChannelInfo(userId)
	if err != nil {
		return "", err
	}
	for _, info := range infos {
		if info.From == from {
			return info.ChannelId, nil
		}
	}

	return "", apperrors.ErrChannelInfoNotFound
}

// GetUserByAuthData 根据用户授权数据获取用户信息，同时刷新session
func (u *UserService) GetUserByAuthData(from common_data.DashFunUserFrom, authData string, onlineOnly bool) (*common_data.DashFunUser, data.ChannelInfo, error) {
	channelInfo, err := u.ProcessAuth(from, authData)
	if err != nil {
		return nil, nil, err
	}

	session := u.session.GetSessionByChannelId(channelInfo.GetChannelId(), true)
	if session != nil {
		session.UpdateLoginInfo(channelInfo)
		return session.User, channelInfo, nil
	}

	if !onlineOnly {
		//TODO session不存在，到redis中查找
		ci, err := u.userChannelRepo.GetByChannelId(channelInfo.GetChannelId())
		if err != nil && !errors.Is(err, apperrors.ErrChannelInfoNotFound) {
			return nil, nil, err
		}
		if ci != nil {
			user, err := u.GetDashFunUser(ci.Id)
			if err != nil {
				return nil, nil, err
			}
			return user, channelInfo, nil
		}
	}

	return nil, nil, apperrors.ErrUserSessionNotExist
}
