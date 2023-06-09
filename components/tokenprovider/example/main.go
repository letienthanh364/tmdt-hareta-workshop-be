package main

import (
	"demo/components/tokenprovider"
	jwtprovider "demo/components/tokenprovider/jwt"
	"fmt"
)

func main() {
	tokenProvider := jwtprovider.NewTokenProvider("toanlecuteee")
	data := tokenprovider.TokenPayload{
		UserId:    12,
		Role:      "admin",
		SessionID: "1232132132",
	}
	token, err := tokenProvider.Generate(data, 30)

	if err != nil {
		panic(err)
	}
	fmt.Println(token)
	res, err := tokenProvider.Validate("eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJwYXlsb2FkIjp7InVzZXJfaWQiOjEyLCJyb2xlIjoiYWRtaW4iLCJzZXNzaW9uX2lkIjoiMTIzMjEzMjEzMiJ9LCJleHAiOjE2ODYyMzg5MjMsImlhdCI6MTY4NjIzODg5M30.PX55zq-LzwDa1ed-4kovMwYFI5EoXcs9KTterWHOxVI")
	if err != nil {
		panic(err)
	}
	fmt.Println(res.UserId)
}
