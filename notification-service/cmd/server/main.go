package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/couchbase/gocb/v2"
	notificationv1 "github.com/nsosyal/notification-service/gen/proto/notification/v1"
	grpchandler "github.com/nsosyal/notification-service/internal/delivery/grpc"
	"github.com/nsosyal/notification-service/internal/middleware"
	"github.com/nsosyal/notification-service/internal/repository"
	"github.com/nsosyal/notification-service/internal/usecase"
	"github.com/nsosyal/notification-service/pkg/metrics"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	cfg := loadConfig()

	// --- Couchbase ---
	cluster, err := gocb.Connect(cfg.CouchbaseConnStr, gocb.ClusterOptions{
		Username: cfg.CouchbaseUser,
		Password: cfg.CouchbasePass,
	})
	if err != nil {
		slog.Error("failed to connect to Couchbase", "err", err)
		os.Exit(1)
	}
	defer cluster.Close(nil)

	if err := cluster.WaitUntilReady(15*time.Second, nil); err != nil {
		slog.Error("Couchbase not ready", "err", err)
		os.Exit(1)
	}

	// --- Dependency wiring (Clean Architecture) ---
	m := metrics.New()
	repo := repository.NewCouchbaseRepository(cluster, cfg.Bucket, cfg.Scope, cfg.Collection)
	uc := usecase.New(repo)
	handler := grpchandler.New(uc, m)

	// --- Rate limiter: 20 burst, 10 req/s per user ---
	rl := middleware.NewRateLimiter(20, 10)

	// --- gRPC server ---
	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(rl.UnaryServerInterceptor()),
		grpc.ChainStreamInterceptor(rl.StreamServerInterceptor()),
	)
	notificationv1.RegisterNotificationServiceServer(grpcServer, handler)
	reflection.Register(grpcServer) // enables grpcurl / Postman

	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", cfg.GRPCPort))
	if err != nil {
		slog.Error("failed to listen", "port", cfg.GRPCPort, "err", err)
		os.Exit(1)
	}

	// --- HTTP server for Prometheus /metrics ---
	httpMux := http.NewServeMux()
	httpMux.Handle("/metrics", metrics.Handler())
	httpMux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	httpServer := &http.Server{
		Addr:    fmt.Sprintf(":%s", cfg.HTTPPort),
		Handler: httpMux,
	}

	// --- Graceful shutdown ---
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		slog.Info("gRPC server starting", "port", cfg.GRPCPort)
		if err := grpcServer.Serve(lis); err != nil {
			slog.Error("gRPC server error", "err", err)
		}
	}()

	go func() {
		slog.Info("HTTP /metrics server starting", "port", cfg.HTTPPort)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("HTTP server error", "err", err)
		}
	}()

	<-quit
	slog.Info("shutdown signal received")

	grpcServer.GracefulStop()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(ctx)

	slog.Info("server stopped gracefully")
}

// config holds all runtime configuration loaded from environment variables.
type config struct {
	GRPCPort         string
	HTTPPort         string
	CouchbaseConnStr string
	CouchbaseUser    string
	CouchbasePass    string
	Bucket           string
	Scope            string
	Collection       string
}

func loadConfig() config {
	return config{
		GRPCPort:         getEnv("GRPC_PORT", "50051"),
		HTTPPort:         getEnv("HTTP_PORT", "8080"),
		CouchbaseConnStr: getEnv("CB_CONN_STR", "couchbase://localhost"),
		CouchbaseUser:    getEnv("CB_USER", "Administrator"),
		CouchbasePass:    getEnv("CB_PASS", "password"),
		Bucket:           getEnv("CB_BUCKET", "nsosyal"),
		Scope:            getEnv("CB_SCOPE", "_default"),
		Collection:       getEnv("CB_COLLECTION", "notifications"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
