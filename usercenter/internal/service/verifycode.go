package service

import (
	"github.com/dashfun_web3/common/apperrors"
	"github.com/dashfun_web3/common/tools"
	"github.com/dashfun_web3/common/tools/collections"
	"math/rand"
	"time"
)

// VerifyCodeService 生成验证码服务，验证码存储于内存，不持久化
// 主要用于登录、注册、找回密码等场景

type VerifyCodeStatus int

const (
	VerifyCodeStatusUnUsed VerifyCodeStatus = iota //未使用
	VerifyCodeStatusUsed                           //已使用
)

const VerifyCodeExpireTime = 5 * 60 * time.Second //验证码过期时间

type VerifyCodeData struct {
	Token  string           `json:"token" bson:"token"`   //验证码token
	Code   string           `json:"code" bson:"code"`     //验证码
	Time   int64            `json:"time" bson:"time"`     //验证码生成时间
	Status VerifyCodeStatus `json:"status" bson:"status"` //验证码状态，0表示未使用，1表示已使用
}

func (v *VerifyCodeData) IsExpired() bool {
	return time.Now().UnixMilli()-v.Time > VerifyCodeExpireTime.Milliseconds()
}

type VerifyCodeService struct {
	codes     collections.Map[string, *VerifyCodeData] //验证码数据
	scheduler *tools.Scheduler
}

func NewVerifyCodeService(scheduler *tools.Scheduler) *VerifyCodeService {
	s := &VerifyCodeService{
		scheduler: scheduler,
	}
	s.init()
	return s
}

func (s *VerifyCodeService) init() {
	s.codes = collections.NewSynchronizedMap[string, *VerifyCodeData]()
	s.scheduler.Add("verify_code_schedule", 1*time.Second, s.schedule)
}

func (s *VerifyCodeService) schedule() {
	// 遍历所有验证码，删除过期的验证码
	// 这里使用了一个新的map来存储过期的验证码，避免在遍历时修改原map
	expiredCodes := make(map[string]*VerifyCodeData)
	s.codes.Range(func(key string, value *VerifyCodeData) bool {
		if value.IsExpired() {
			expiredCodes[key] = value
		}
		return true
	})

	for key := range expiredCodes {
		s.codes.Delete(key)
	}
}

// RequestVerifyCode 请求生成验证码，同一个token会覆盖之前的验证码请求
func (s *VerifyCodeService) RequestVerifyCode(token string) *VerifyCodeData {
	code := s.makeVerifyCode()
	verifyCode := &VerifyCodeData{
		Token:  token,
		Code:   code,
		Time:   time.Now().UnixMilli(),
		Status: VerifyCodeStatusUnUsed,
	}
	s.codes.Set(token, verifyCode)
	return verifyCode
}

func (s *VerifyCodeService) VerifyCode(token, code string) (bool, error) {
	vc, existed := s.codes.Get(token)
	if !existed {
		return false, apperrors.ErrVerifyCodeNotFound
	}

	if vc.IsExpired() {
		return false, apperrors.ErrVerifyCodeExpired
	}

	if vc.Code != code {
		return false, apperrors.ErrVerifyCodeInvalid
	}

	vc.Status = VerifyCodeStatusUsed
	return true, nil
}

func (s *VerifyCodeService) makeVerifyCode() string {
	letters := []rune("ABCDEFGHJKMNPQRSTUVWXYZ")
	numbers := []rune("23456789")
	code := make([]rune, 6)
	for i := range code {
		if i%2 == 0 {
			code[i] = letters[rand.Intn(len(letters))]
		} else {
			code[i] = numbers[rand.Intn(len(numbers))]
		}
	}
	return string(code)
}
