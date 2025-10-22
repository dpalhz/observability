package repository

import (
	"context"
)

type DB map[int]Todo

type repository struct {
	db map[int]Todo
}

func NewRepository(db DB) repository {
	return repository{
		db: db,
	}
}

func (r repository) GetTodoById(ctx context.Context, params GetTodoByIdParams) (GetTodoByIdReturns, error) {
	val, ok := r.db[params.Id]
	if !ok {
		return GetTodoByIdReturns{}, ErrTodoNotFound
	}
	return GetTodoByIdReturns{
		Todo: Todo{
			Id:     val.Id,
			Title:  val.Title,
			UserId: val.UserId,
		},
	}, nil
}
