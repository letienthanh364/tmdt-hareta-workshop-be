package common

import "os"

const (
	DbTypeRestaurant = 1
	DbTypeFood       = 2
	DbTypeItem
	DbTypeOrder
	DbTypeCategory = 3
	DbTypeUser     = 4
)

var (
	Host      = "smtp.gmail.com"
	Port      = "587"
	RedisPort = "localhost:6379"
	Username  = os.Getenv("username")
	Password  = os.Getenv("password")
)

const (
	ExpiryAccessToken  = 60 * 30
	ExpiryRefreshToken = 60 * 30 * 24 * 7
	CurrentUser        = "user"
)
