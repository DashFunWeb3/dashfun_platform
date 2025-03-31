package events

import (
	"github.com/dashfun_web3/common/events"
	"github.com/dashfun_web3/usercenter/internal/common"
)

type ConfigChangedEvent struct {
	OldConfig common.RemoteConfig
	NewConfig common.RemoteConfig
}

var ConfigChangedEvents = events.NewEvent[ConfigChangedEvent]()
