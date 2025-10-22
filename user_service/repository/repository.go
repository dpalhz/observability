package repository

import (
	"context"
)

type DB map[int]User

type repository struct {
	db map[int]User
}

func NewRepository(db DB) repository {
	return repository{
		db: db,
	}
}

func (r repository) GetUserById(ctx context.Context, params GetUserByIdParams) (GetUserByIdReturns, error) {
	val, ok := r.db[params.Id]
	if !ok {
		return GetUserByIdReturns{}, ErrUserNotFound
	}
	return GetUserByIdReturns{
		User: User{
			Id:       val.Id,
			Username: val.Username,
		},
	}, nil
}
