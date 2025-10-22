package usecase

import (
	"context"
	"observability/bridge"
	"observability/repository"
)

type GetTodoByIdParams struct {
	Id int
}

type GetTodoByIdReturns struct {
	Todo repository.Todo
	User bridge.User
}

type Contract interface {
	GetTodoById(ctx context.Context, params GetTodoByIdParams) (GetTodoByIdReturns, error)
}
