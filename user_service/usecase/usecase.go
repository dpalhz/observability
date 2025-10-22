package usecase

import (
	"context"
	"observability/repository"
)

type usecase struct {
	r repository.Contract
}

func NewUsecase(r repository.Contract) usecase {
	return usecase{
		r: r,
	}
}

func (u usecase) GetUserById(ctx context.Context, params GetUserByIdParams) (GetUserByIdReturns, error) {
	result, err := u.r.GetUserById(ctx, repository.GetUserByIdParams{
		Id: params.Id,
	})
	if err != nil {
		return GetUserByIdReturns{}, err
	}
	return GetUserByIdReturns{
		User: result.User,
	}, nil
}
