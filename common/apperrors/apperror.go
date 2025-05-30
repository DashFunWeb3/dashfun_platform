package apperrors

import "github.com/pkg/errors"

var (
	ErrUserNotFound               = newError("user not found")
	ErrUserSessionNotExist        = newError("user not online")
	ErrUserGameSaveDataNotExisted = newError("User Game Save Data Not Existed")
	ErrRechargeOrderNotFound      = newError("order not found")
	ErrRechargeOrderStatus        = newError("order status error")
	ErrRechargeOrderCantCancel    = newError("you can't cancel this order")
	ErrUserPhotoNotExist          = newError("user photo not exist")
	ErrPaymentNotEnoughBalance    = newError("not enough balance")

	ErrAccountNotFound          = newError("account not found")
	ErrAccountAlreadyExists     = newError("account already exists")
	ErrAccountPasswordIncorrect = newError("incorrect username or password")
	ErrAccountFrozen            = newError("account frozen")
	ErrAccountUnvalidated       = newError("account unvalidated")

	ErrUnknownChannel      = newError("unknown channel")
	ErrChannelInfoNotFound = newError("channel info not found")

	ErrChannelNotLogin = newError("channel not login")

	ErrAuthMetadataNotFound = newError("metadata not found")

	ErrUserCannotCreateOnChannel = newError("user cannot create on this channel")

	ErrLeaderboardNotExisted          = newError("leaderboard not existed")
	ErrLeaderboardExisted             = newError("leaderboard existed")
	ErrLeaderboardProcessorNotExisted = newError("leaderboard processor not existed")

	ErrVerifyCodeNotFound        = newError("verify code not found")
	ErrVerifyCodeExpired         = newError("verify code expired")
	ErrVerifyCodeInvalid         = newError("verify code incorrect")
	ErrVerifyCodeTooManyRequests = newError("too many requests, please try again later")
	ErrTokenInvalid              = newError("token invalid")
	ErrTokenExpired              = newError("token expired")

	ErrOperationNotSupported = newError("operation not supported")
)

func newError(msg string) error {
	return errors.New(msg)
}
