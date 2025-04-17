package service

import (
	"github.com/dashfun_web3/common/apperrors"
	"github.com/dashfun_web3/common/snowflake"
	"github.com/dashfun_web3/common/tools"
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

func (s *sessions) Len() int {
	s.RLock()
	defer s.RUnlock()
	return len(s.sessions)
}

func (s *sessions) clearTimeoutSessions() {
	s.Lock()
	defer s.Unlock()
	for _, v := range s.sessions {
		if v.RemoveTimeoutLoginInfo(15 * time.Minute) {
			// 如果session没有登录信息了，则移除session
			delete(s.sessions, v.User.Id)
		}
	}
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

type SessionService struct {
	scheduler *tools.Scheduler

	idGen      *snowflake.Worker
	sessions   *sessions
	channelIds *channelIds
	removeLock sync.Mutex
}

func NewSessionService(scheduler *tools.Scheduler) *SessionService {
	s := &SessionService{scheduler: scheduler}
	s.init()
	return s
}

func (s *SessionService) init() {
	s.idGen = snowflake.Must(snowflake.GetWorker(common_data.WorkerSessionId))
	s.sessions = &sessions{
		sessions: make(map[string]*data.UserSession),
	}
	s.channelIds = &channelIds{
		channelIds: make(map[string]string),
	}

	s.scheduler.Add("sessions_schedule", 1*time.Minute, s.schedule)

}

func (s *SessionService) schedule() {
	s.sessions.clearTimeoutSessions()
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

// CreateOrUpdateSession 创建或更新session，如果session已存在，则更新登录信息
func (s *SessionService) CreateOrUpdateSession(user *common_data.DashFunUser, channel data.ChannelInfo) *data.UserSession {
	session := &data.UserSession{}
	session.Id = s.newSessionId()
	session.User = user
	as := s.sessions.AddSession(session, channel)
	s.channelIds.AddChannelId(channel.GetChannelId(), user.Id)
	return as
}

// RemoveSessionChannel 移除用户的一个channel，如果用户没有其他channel，则移除整个session
// 返回session，以及session是否被移除了
//func (s *SessionService) RemoveSessionChannel(userId string, channel data.ChannelInfo) (session *data.UserSession, sessionRemoved bool) {
//	sessionRemoved = false
//	s.channelIds.removeChannelId(channel.GetChannelId())
//	session = s.GetSession(userId)
//	if session != nil {
//		session.RemoveLoginInfo(channel)
//		if len(session.LoginInfo) == 0 {
//			sessionRemoved = true
//			s.sessions.RemoveSession(userId)
//		}
//		return
//	}
//	return
//}

func (s *SessionService) GetSession(userId string) *data.UserSession {
	return s.sessions.GetSession(userId)
}

// GetSessionByChannelId 通过channelId获取session，是否更新session
func (s *SessionService) GetSessionByChannelId(channelId string, update bool) *data.UserSession {
	userId, ok := s.channelIds.GetUserId(channelId)
	if ok {
		session := s.GetSession(userId)
		if session != nil && update {
			// 更新session的登录时间
			session.UpdateHeartbeat(channelId)
		}
		return session
	}
	return nil
}
