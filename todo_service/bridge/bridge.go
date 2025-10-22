package bridge

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"observability/util"
)

type bridge struct {
	c *util.HTTPClient
}

func NewBridge(c *util.HTTPClient) bridge {
	return bridge{
		c: c,
	}
}

func (b bridge) GetUserById(ctx context.Context, params GetUserByIdParams) (GetUserByIdReturns, error) {
	h, d, err := b.c.Request(ctx, http.MethodGet, fmt.Sprintf("/users/%d", params.Id), nil, nil)
	if err != nil {
		if h != nil && h.StatusCode == http.StatusNotFound {
			return GetUserByIdReturns{}, ErrUserNotFound
		}
		return GetUserByIdReturns{}, err
	}

	var u User
	err = json.Unmarshal(d, &u)
	if err != nil {
		return GetUserByIdReturns{}, err
	}

	return GetUserByIdReturns{
		User: u,
	}, nil
}
