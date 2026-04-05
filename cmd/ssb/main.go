// Package main provides the Simple Service Bus server.
package main

import (
	"context"
	"log"
	"log/slog"
	httpPkg "net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/htunn/simple-service-bus/pkg/broker/memory"
	"github.com/htunn/simple-service-bus/pkg/message"
	"github.com/htunn/simple-service-bus/pkg/middleware/logger"
	"github.com/htunn/simple-service-bus/pkg/middleware/metrics"
	httpTransport "github.com/htunn/simple-service-bus/pkg/transport/http"
	wsTransport "github.com/htunn/simple-service-bus/pkg/transport/websocket"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	slog.Info("Starting Simple Service Bus")

	broker := memory.New()

	_ = logger.DefaultConfig()
	_ = metrics.DefaultConfig()

	httpTrans := httpTransport.New()

	httpTrans.SetHandler(func(ctx context.Context, msg *message.Message) (*message.Message, error) {
		if err := broker.Publish(ctx, "default", msg); err != nil {
			return nil, err
		}
		return msg, nil
	})

	wsTrans := wsTransport.New()

	wsTrans.SetHandler(func(ctx context.Context, msg *message.Message) (*message.Message, error) {
		if err := broker.Publish(ctx, "default", msg); err != nil {
			return nil, err
		}
		return msg, nil
	})

	go func() {
		mux := httpPkg.NewServeMux()
		mux.Handle("/metrics", promhttp.Handler())
		mux.HandleFunc("/health", func(w httpPkg.ResponseWriter, r *httpPkg.Request) {
			w.WriteHeader(httpPkg.StatusOK)
			w.Write([]byte("OK"))
		})

		server := &httpPkg.Server{
			Addr:    ":9090",
			Handler: mux,
		}

		slog.Info("Metrics and health server starting", "addr", ":9090")
		if err := server.ListenAndServe(); err != nil && err != httpPkg.ErrServerClosed {
			log.Printf("Metrics server error: %v", err)
		}
	}()

	if err := httpTrans.Listen(ctx, ":8080"); err != nil {
		slog.Error("Failed to start HTTP transport", "error", err)
		os.Exit(1)
	}
	slog.Info("HTTP transport listening", "addr", ":8080")

	if err := wsTrans.Listen(ctx, ":8081"); err != nil {
		slog.Error("Failed to start WebSocket transport", "error", err)
		os.Exit(1)
	}
	slog.Info("WebSocket transport listening", "addr", ":8081")

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	<-sigChan
	slog.Info("Shutting down gracefully...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := httpTrans.Close(shutdownCtx); err != nil {
		slog.Error("Error closing HTTP transport", "error", err)
	}

	if err := wsTrans.Close(shutdownCtx); err != nil {
		slog.Error("Error closing WebSocket transport", "error", err)
	}

	slog.Info("Shutdown complete")
}
