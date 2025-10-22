package usecase

import (
	"context"
	"observability/repository"
)

type GetUserByIdParams struct {
	Id int
}

type GetUserByIdReturns struct {
	User repository.User
}

type Contract interface {
	GetUserById(ctx context.Context, params GetUserByIdParams) (GetUserByIdReturns, error)
}
