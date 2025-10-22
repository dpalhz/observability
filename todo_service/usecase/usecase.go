package usecase

import (
	"context"
	"observability/bridge"
	"observability/repository"
)

type usecase struct {
	r repository.Contract
	b bridge.Contract
}

func NewUsecase(r repository.Contract, b bridge.Contract) usecase {
	return usecase{
		r: r,
		b: b,
	}
}

func (u usecase) GetTodoById(ctx context.Context, params GetTodoByIdParams) (GetTodoByIdReturns, error) {
	result, err := u.r.GetTodoById(ctx, repository.GetTodoByIdParams{
		Id: params.Id,
	})
	if err != nil {
		return GetTodoByIdReturns{}, err
	}

	userResult, err := u.b.GetUserById(ctx, bridge.GetUserByIdParams{
		Id: result.Todo.UserId,
	})
	if err != nil {
		return GetTodoByIdReturns{}, err
	}

	return GetTodoByIdReturns{
		Todo: result.Todo,
		User: userResult.User,
	}, nil
}
