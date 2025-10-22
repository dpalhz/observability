package repository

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
	Id       int
	Username string
}

type GetUserByIdReturns struct {
	User User
}

type Contract interface {
	GetUserById(ctx context.Context, params GetUserByIdParams) (GetUserByIdReturns, error)
}
