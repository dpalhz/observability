package repository

import (
	"context"
	"errors"
)

var (
	ErrTodoNotFound = errors.New("todo not found")
)

type GetTodoByIdParams struct {
	Id int
}

type Todo struct {
	Id     int
	Title  string
	UserId int
}

type GetTodoByIdReturns struct {
	Todo Todo
}

type Contract interface {
	GetTodoById(ctx context.Context, params GetTodoByIdParams) (GetTodoByIdReturns, error)
}
