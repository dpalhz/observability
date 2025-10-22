package bridge

import (
	"context"
	"errors"
)

var (
	ErrUserNotFound = errors.New("user not found")
)

type GetUserByIdParams struct {
	Id int
}

type User struct {
	Id       int    `json:"id"`
	Username string `json:"username"`
}

type GetUserByIdReturns struct {
	User User `json:"user"`
}

type Contract interface {
	GetUserById(ctx context.Context, params GetUserByIdParams) (GetUserByIdReturns, error)
}
