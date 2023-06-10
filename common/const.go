package common

import "os"

const (
	DbTypeUser = iota
	DbTypeImage
)
const (
	UserVerification     = "USER_VERIFICATION"
	UserVerificationTime = "USER_VERIFICATION_TIME"
)

var (
	Host     = "smtp.gmail.com"
	Port     = "587"
	Username = os.Getenv("username")
	Password = os.Getenv("password")
)

const (
	ExpiryAccessToken  = 60 * 60 * 12 * 365
	ExpiryRefreshToken = 60 * 30 * 24 * 7
	CurrentUser        = "user"
)
