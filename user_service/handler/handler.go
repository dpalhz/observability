package handler

import (
	"net/http"
	"observability/usecase"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

type handler struct {
	u usecase.Contract
}

func NewHandler(u usecase.Contract) handler {
	return handler{
		u: u,
	}
}

func (h handler) NoRoute(ctx *gin.Context) {
	ctx.Error(ErrNoRoute)
}

type GetUserByIdURI struct {
	Id int `uri:"id" binding:"required"`
}

func (h handler) GetUserById(ctx *gin.Context) {
	var uri GetUserByIdURI
	err := ctx.ShouldBindUri(&uri)
	if err != nil {
		ctx.Error(ErrInvalidURI)
		return
	}

	result, err := h.u.GetUserById(ctx.Request.Context(), usecase.GetUserByIdParams{
		Id: uri.Id,
	})
	if err != nil {
		ctx.Error(err)
		if span := trace.SpanFromContext(ctx.Request.Context()); span != nil {
			span.SetStatus(codes.Error, err.Error())
			span.RecordError(err)
		}
		return
	}

	resultDTO := UserDTO{
		Id:       result.User.Id,
		Username: result.User.Username,
	}
	ctx.JSON(http.StatusOK, resultDTO)
}
