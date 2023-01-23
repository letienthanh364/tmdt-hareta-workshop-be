package common

import "os"

const (
	DbTypeRestaurant = 1
	DbTypeFood       = 2
	DbTypeCategory   = 3
	DbTypeUser       = 4
)

var (
	Host      = "smtp.mailer.com"
	Port      = "587"
	RedisPort = "localhost:6379"
	Username  = os.Getenv("username")
	Password  = os.Getenv("password")
)

const (
	CurrentUser = "user"
)
