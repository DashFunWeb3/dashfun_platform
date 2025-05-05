package data

import (
	"github.com/dashfun_web3/common/events"
)

type UserRefreshEvent struct {
}

var UserRefreshEvt = &UserRefreshEvent{}

type UserLoginEvent struct {
	User *User
}

type UserLogoutEvent struct {
	User *User
}

type NewUserEvent struct {
	User *User
}

type UserPaidEvent struct {
	User   *User
	Day    int
	Amount int
	Item   string
}

func NewUserLoginEvent(user *User) *UserLoginEvent {
	return &UserLoginEvent{
		User: user,
	}
}

func NewUserLogoutEvent(user *User) *UserLogoutEvent {
	return &UserLogoutEvent{
		User: user,
	}
}

func NewNewUserEvent(user *User) *NewUserEvent {
	return &NewUserEvent{
		User: user,
	}
}

func NewPaidEvent(user *User, day int, amount int, item string) *UserPaidEvent {
	return &UserPaidEvent{
		User:   user,
		Day:    day,
		Amount: amount,
		Item:   item,
	}
}

var UserRefreshEvents = events.NewEvent[*UserRefreshEvent]()
var UserLoginEvents = events.NewEvent[*UserLoginEvent]()
var UserLogoutEvents = events.NewEvent[*UserLogoutEvent]()
var NewUserEvents = events.NewEvent[*NewUserEvent]()
var UserPaidEvents = events.NewEvent[*UserPaidEvent]()
