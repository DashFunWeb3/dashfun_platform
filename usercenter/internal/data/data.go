package data

import (
	"github.com/dashfun_web3/common/apperrors"
	"github.com/dashfun_web3/common_data"
	"sync"
	"time"
)

type ChannelInfo interface {
	GetFrom() common_data.DashFunUserFrom
	GetChannelId() string
	GetDisplayName() string
	GetUsername() string
	GetAvatar() []byte
	GetAuthData() string
}

type AvatarProvider interface {
	GetAvatar() []byte
}

type UserSession struct {
	Id            string                   //session id
	User          *common_data.DashFunUser //用户信息，同一用户可能有多个login session
	LoginInfo     map[string]*LoginInfo    //用户登录信息, key为用户的channelId
	LoginInfoLock sync.RWMutex
}

func (s *UserSession) GetLoginInfo(channelId string) *LoginInfo {
	s.LoginInfoLock.RLock()
	defer s.LoginInfoLock.RUnlock()
	return s.LoginInfo[channelId]
}

// UpdateLoginInfo 更新用户登录信息, 如果channelId不存在，则新增
func (s *UserSession) UpdateLoginInfo(channelInfo ChannelInfo) {
	s.LoginInfoLock.Lock()
	defer s.LoginInfoLock.Unlock()
	loginInfo := &LoginInfo{
		ChannelInfo:   channelInfo,
		LoginTime:     time.Now().Unix(),
		HeartbeatTime: time.Now().Unix(),
	}
	s.LoginInfo[channelInfo.GetChannelId()] = loginInfo
}

func (s *UserSession) UpdateHeartbeat(channelInfo ChannelInfo) error {
	loginInfo := s.GetLoginInfo(channelInfo.GetChannelId())
	if loginInfo == nil {
		return apperrors.ErrChannelNotLogin
	}
	loginInfo.HeartbeatTime = time.Now().Unix()
	return nil
}

func (s *UserSession) RemoveLoginInfo(channelInfo ChannelInfo) bool {
	loginInfo := s.GetLoginInfo(channelInfo.GetChannelId())
	if loginInfo == nil {
		return false
	}
	s.LoginInfoLock.Lock()
	defer s.LoginInfoLock.Unlock()
	delete(s.LoginInfo, channelInfo.GetChannelId())
	return true
}

type LoginInfo struct {
	ChannelInfo   ChannelInfo // 渠道信息
	LoginTime     int64
	HeartbeatTime int64
}
