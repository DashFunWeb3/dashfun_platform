package service

import (
	"github.com/dashfun_web3/common/apperrors"
	"github.com/dashfun_web3/common/snowflake"
	"github.com/dashfun_web3/common_data"
	"github.com/dashfun_web3/usercenter/internal/data"
	"strconv"
	"sync"
	"time"
)

type sessions struct {
	sessions map[string]*data.UserSession // user id -> session
	sync.RWMutex
}

func (s *sessions) GetSession(userId string) *data.UserSession {
	s.RLock()
	defer s.RUnlock()
	session := s.sessions[userId]
	return session
}

// AddSession 增加一个session，如果当前用户已有session，则只更新loginInfo
func (s *sessions) AddSession(session *data.UserSession, loginChannelInfo data.ChannelInfo) *data.UserSession {
	s.Lock()
	defer s.Unlock()
	curr := s.sessions[session.User.Id]
	if curr == nil {
		s.sessions[session.User.Id] = session
		curr = session
		curr.LoginInfo = make(map[string]*data.LoginInfo)
	}
	loginKey := loginChannelInfo.GetChannelId()
	t := time.Now().Unix()
	curr.LoginInfo[loginKey] = &data.LoginInfo{
		ChannelInfo:   loginChannelInfo,
		LoginTime:     t,
		HeartbeatTime: t,
	}
	return curr
}

func (s *sessions) RemoveSession(userId string) {
	s.Lock()
	defer s.Unlock()
	delete(s.sessions, userId)
}

func newSessions() *sessions {
	return &sessions{
		sessions: make(map[string]*data.UserSession),
	}
}

// channelId => userId，用于通过channelId快速查找userId
type channelIds struct {
	sync.RWMutex
	channelIds map[string]string
}

func (c *channelIds) AddChannelId(channelId, userId string) {
	c.Lock()
	defer c.Unlock()
	c.channelIds[channelId] = userId
}

func (c *channelIds) GetUserId(channelId string) (string, bool) {
	c.RLock()
	defer c.RUnlock()
	id, ok := c.channelIds[channelId]
	return id, ok
}

func (c *channelIds) removeChannelId(channelId string) {
	c.Lock()
	defer c.Unlock()
	delete(c.channelIds, channelId)
}

func newChannelIds() *channelIds {
	return &channelIds{
		channelIds: make(map[string]string),
	}
}

type SessionService struct {
	idGen      *snowflake.Worker
	sessions   *sessions
	channelIds *channelIds
	removeLock sync.Mutex
}

func NewSessionService() *SessionService {
	s := &SessionService{}
	s.idGen = snowflake.Must(snowflake.GetWorker(common_data.WorkerSessionId))
	s.sessions = newSessions()
	s.channelIds = newChannelIds()
	return s
}

func (s *SessionService) newSessionId() string {
	id := s.idGen.NextId()
	return strconv.FormatInt(id, 36)
}

func (s *SessionService) UpdateSession(userId string, channelInfo data.ChannelInfo) error {
	session := s.GetSession(userId)
	if session != nil {
		session.UpdateLoginInfo(channelInfo)
		s.channelIds.AddChannelId(channelInfo.GetChannelId(), userId)
	} else {
		return apperrors.ErrUserSessionNotExist
	}
	return nil
}

func (s *SessionService) CreateSession(user *common_data.DashFunUser, channel data.ChannelInfo) *data.UserSession {
	session := &data.UserSession{}
	session.Id = s.newSessionId()
	session.User = user
	as := s.sessions.AddSession(session, channel)

	s.channelIds.AddChannelId(channel.GetChannelId(), user.Id)

	return as
}

// RemoveSessionChannel 移除用户的一个channel，如果用户没有其他channel，则移除整个session
// 返回session，以及session是否被移除了
func (s *SessionService) RemoveSessionChannel(userId string, channel data.ChannelInfo) (session *data.UserSession, sessionRemoved bool) {
	sessionRemoved = false
	s.channelIds.removeChannelId(channel.GetChannelId())
	session = s.GetSession(userId)
	if session != nil {
		session.RemoveLoginInfo(channel)
		if len(session.LoginInfo) == 0 {
			sessionRemoved = true
			s.sessions.RemoveSession(userId)
		}
		return
	}
	return
}

func (s *SessionService) GetSession(userId string) *data.UserSession {
	return s.sessions.GetSession(userId)
}

func (s *SessionService) GetSessionByChannelId(channelId string) *data.UserSession {
	userId, ok := s.channelIds.GetUserId(channelId)
	if ok {
		return s.GetSession(userId)
	}
	return nil
}
