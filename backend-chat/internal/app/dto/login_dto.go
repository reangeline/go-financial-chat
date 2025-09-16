package dto

import (
	"time"
)

type LoginInputDTO struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginOutputDTO struct {
	UserName         string
	AccessToken      string
	AccessExpiresAt  time.Time
	RefreshToken     string
	RefreshExpiresAt time.Time
	SessionID        string
}
