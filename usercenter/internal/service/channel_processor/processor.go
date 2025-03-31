package channel_processor

import (
	"github.com/dashfun_web3/usercenter/internal/data"
	"time"
)

// ChannelProcessor 处理渠道的token，返回验证过的数据
type ChannelProcessor interface {
	Process(authData string, expIn time.Duration) (data.ChannelInfo, error)
}
