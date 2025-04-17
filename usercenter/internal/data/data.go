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

func (s *UserSession) GetLoginInfoByFrom(from common_data.DashFunUserFrom) *LoginInfo {
	s.LoginInfoLock.RLock()
	defer s.LoginInfoLock.RUnlock()
	for _, v := range s.LoginInfo {
		if v.ChannelInfo.GetFrom() == from {
			return v
		}
	}
	return nil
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

func (s *UserSession) UpdateHeartbeat(channelId string) error {
	loginInfo := s.GetLoginInfo(channelId)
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

// RemoveTimeoutLoginInfo 删除超时的登录信息
// return true表示所有的登录信息都被删除了
func (s *UserSession) RemoveTimeoutLoginInfo(timeout time.Duration) bool {
	s.LoginInfoLock.Lock()
	defer s.LoginInfoLock.Unlock()
	for k, v := range s.LoginInfo {
		if v.HeartbeatTime+int64(timeout.Seconds()) < time.Now().Unix() {
			delete(s.LoginInfo, k)
		}
	}
	return len(s.LoginInfo) == 0
}

type LoginInfo struct {
	ChannelInfo   ChannelInfo // 渠道信息
	LoginTime     int64
	HeartbeatTime int64 //Unix时间戳，单位秒
}
