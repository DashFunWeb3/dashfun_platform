package service

import (
	"firebase_bot/internal/conf"
	"firebase_bot/internal/data"
	"firebase_bot/internal/firebase"
	"github.com/dashfun_web3/common/tools"
	"github.com/dashfun_web3/common/tools/collections"
	"time"
)

type FirebaseService struct {
	schedule *tools.Scheduler
	clients  collections.Map[string, *firebase.FirebaseUser]
}

func NewFirebaseService(schedule *tools.Scheduler) *FirebaseService {
	fs := &FirebaseService{
		schedule: schedule,
	}
	fs.init()
	return fs
}

func (fs *FirebaseService) init() {
	fs.clients = collections.NewSynchronizedMap[string, *firebase.FirebaseUser]()
	data.UserLoginEvents.On(fs.onUserLogin)
	data.UserLogoutEvents.On(fs.onUserLogoff)
	data.NewUserEvents.On(fs.onUserCreated)
}

func (fs *FirebaseService) onUserCreated(evt *data.NewUserEvent) {
	fs.reportLogin(evt.User, true)
}

func (fs *FirebaseService) onUserLogin(evt *data.UserLoginEvent) {
	fs.reportLogin(evt.User, false)
}

func (fs *FirebaseService) onUserLogoff(event *data.UserLogoutEvent) {
	user := event.User
	if fs.clients.Exists(user.GetUID()) {
		fs.clients.Delete(user.GetUID())
	}
}

func (fs *FirebaseService) reportLogin(user *data.User, isNew bool) {
	c, ok := fs.clients.Get(user.GetUID())
	if !ok {
		cfg := conf.LC().FAConfig
		c = firebase.NewFirebaseUser(user, cfg, isNew)
		fs.clients.Set(user.GetUID(), c)
	}
	c.LoginReport()
}

func (fs *FirebaseService) Run() {
	fs.schedule.Add("firebase_service_tick", 1*time.Second, fs.tick)
}

func (fs *FirebaseService) tick() {
	fs.clients.Range(func(key string, user *firebase.FirebaseUser) bool {
		user.Active(int((1 * time.Second).Milliseconds()))
		return true
	})
}
