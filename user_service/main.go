package main

import (
	"context"
	"fmt"
	"net/http"
	"observability/handler"
	"observability/middleware"
	"observability/repository"
	"observability/usecase"
	"observability/util"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	config := util.NewConfig(
		os.Getenv(util.EnvPort),
		os.Getenv(util.ServiceName),
		os.Getenv(util.OTELExporterOTLPEndpoint),
	)
	util.InitZapSugaredLogger(config.ServiceName())

	ctx := context.Background()
	tracerShutdown, err := util.InitTracer(ctx, config.ServiceName(), config.OTELExporterOTLPEndpoint())
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to initialize tracing: %v\n", err)
		os.Exit(1)
	}
	defer func() {
		if err := tracerShutdown(ctx); err != nil {
			fmt.Fprintf(os.Stderr, "failed to shutdown tracer: %v\n", err)
		}
	}()

	metricsShutdown, err := util.InitMetrics(ctx, config.ServiceName(), config.OTELExporterOTLPEndpoint())
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to initialize metrics: %v\n", err)
		os.Exit(1)
	}
	defer func() {
		if err := metricsShutdown(ctx); err != nil {
			fmt.Fprintf(os.Stderr, "failed to shutdown metrics: %v\n", err)
		}
	}()

	e := gin.New()
	e.ContextWithFallback = true

	db := map[int]repository.User{
		1: {
			Id:       1,
			Username: "John Doe",
		},
		2: {
			Id:       2,
			Username: "Melissa",
		},
	}

	r := repository.NewRepository(db)
	u := usecase.NewUsecase(r)
	h := handler.NewHandler(u)

	e.Use(middleware.TracingMiddleware(config.ServiceName()), middleware.Logger(), gin.Recovery(), middleware.ErrorMiddleware(), middleware.MetricsMiddleware())
	e.GET("/users/:id", h.GetUserById)
	e.NoRoute(h.NoRoute)

	s := &http.Server{
		Addr:    fmt.Sprintf(":%s", config.Port()),
		Handler: e,
	}

	go func() {
		util.Log.Infow("server starting", "port", config.Port())
		if err := s.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			util.Log.Errorw("server failed to start", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	util.Log.Infof("server shutting down")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := s.Shutdown(ctx); err != nil {
		util.Log.Infow("server forced to shutdown", "error", err)
	} else {
		util.Log.Infof("server gracefully stopped")
	}
}
