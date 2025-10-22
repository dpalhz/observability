package middleware

import (
	"errors"
	"net/http"
	"observability/bridge"
	"observability/handler"
	"observability/repository"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

func ErrorMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Next()
		if len(ctx.Errors) == 0 {
			return
		}
		err := ctx.Errors[0]

		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": err,
			})
			return
		}

		status := http.StatusInternalServerError

		if errors.Is(err, handler.ErrNoRoute) {
			status = http.StatusNotFound
		} else if errors.Is(err, handler.ErrInvalidURI) {
			status = http.StatusBadRequest
		} else if errors.Is(err, repository.ErrTodoNotFound) {
			status = http.StatusNotFound
		} else if errors.Is(err, bridge.ErrUserNotFound) {
			status = http.StatusNotFound
		}

		ctx.JSON(status, gin.H{
			"error": err,
		})
	}
}
