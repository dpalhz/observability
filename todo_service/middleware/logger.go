package middleware

import (
	"observability/util"
	"time"

	"github.com/gin-gonic/gin"
)

func Logger() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		log := util.Log

		startTime := time.Now()
		ctx.Next()
		endTime := time.Now()
		latency := endTime.Sub(startTime).String()

		if lastErr := ctx.Errors.Last(); lastErr == nil {
			log.Infow("Info",
				"method", ctx.Request.Method,
				"uri", ctx.Request.RequestURI,
				"status", ctx.Writer.Status(),
				"latency", latency,
				"client_ip", ctx.ClientIP(),
				"host", ctx.Request.Host,
			)
			return
		}

		log.Errorw("Error",
			"method", ctx.Request.Method,
			"uri", ctx.Request.RequestURI,
			"status", ctx.Writer.Status(),
			"latency", latency,
			"client_ip", ctx.ClientIP(),
			"host", ctx.Request.Host,
		)
	}
}
