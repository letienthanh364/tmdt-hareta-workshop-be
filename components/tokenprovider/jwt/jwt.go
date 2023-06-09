package jwtprovider

import (
	"demo/components/tokenprovider"
	"github.com/golang-jwt/jwt/v5"
	"time"
)

type jwtProvider struct {
	secret string
}

func NewTokenProvider(secret string) *jwtProvider {
	return &jwtProvider{secret: secret}
}

type CustomClaim struct {
	Payload tokenprovider.TokenPayload `json:"payload"`
	jwt.RegisteredClaims
}

func (s *jwtProvider) Generate(data tokenprovider.TokenPayload, expiry int) (*tokenprovider.Token, error) {
	NewClaim := jwt.NewWithClaims(jwt.SigningMethodHS256, CustomClaim{
		Payload: data,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Local().Add(time.Second * time.Duration(expiry))),
			IssuedAt:  jwt.NewNumericDate(time.Now().Local()),
		},
	})
	token, err := NewClaim.SignedString([]byte(s.secret))
	if err != nil {
		return nil, err
	}

	return &tokenprovider.Token{
		Token:   token,
		Created: time.Now(),
		Expiry:  expiry,
	}, nil
}

func (s *jwtProvider) Validate(token string) (*tokenprovider.TokenPayload, error) {
	res, err := jwt.ParseWithClaims(token, &CustomClaim{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.secret), nil
	})

	if err != nil {
		return nil, tokenprovider.ErrInvalidToken
	}

	if !res.Valid {
		return nil, tokenprovider.ErrInvalidToken
	}

	claims, ok := res.Claims.(*CustomClaim)
	if !ok {
		return nil, tokenprovider.ErrInvalidToken
	}

	// return the token
	return &claims.Payload, nil
}
