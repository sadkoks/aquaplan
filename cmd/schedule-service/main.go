package main

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aquariumcare/planner/internal/pkg/cache"
	"github.com/aquariumcare/planner/internal/pkg/clock"
	"github.com/aquariumcare/planner/internal/pkg/config"
	"github.com/aquariumcare/planner/internal/pkg/events"
	kafkax "github.com/aquariumcare/planner/internal/pkg/kafka"
	"github.com/aquariumcare/planner/internal/pkg/migrate"
	"github.com/aquariumcare/planner/internal/pkg/shard"
	"github.com/aquariumcare/planner/internal/pkg/sqlutil"
	schedulev1 "github.com/aquariumcare/planner/internal/pb/schedulev1"
	"github.com/aquariumcare/planner/internal/schedule"
	"github.com/aquariumcare/planner/internal/schedule/pgstore"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"google.golang.org/grpc"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(log)
	cfg := config.FromEnv("schedule-service")
	if os.Getenv("HTTP_ADDR") == "" {
		cfg.HTTPAddr = ":8081"
	}
	if os.Getenv("GRPC_ADDR") == "" {
		cfg.GRPCAddr = ":9091"
	}

	log.Info("starting", "service", cfg.ServiceName, "http", cfg.HTTPAddr, "grpc", cfg.GRPCAddr, "redis", cfg.RedisAddr, "aquarium_grpc", cfg.AquariumGRPC)
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	pools, rawPools, err := sqlutil.ConnectPools(ctx, cfg.PostgresDSNs)
	if err != nil {
		log.Error("postgres", "error", err)
		os.Exit(1)
	}
	defer func() {
		for _, p := range rawPools {
			p.Close()
		}
	}()

	migDir := os.Getenv("SCHEDULE_MIGRATIONS")
	if migDir == "" {
		migDir = "migrations/schedule"
	}
	if err := migrate.Apply(ctx, pools, migDir); err != nil {
		log.Error("migrate", "error", err)
		os.Exit(1)
	}

	tankClient, conn, err := schedule.NewGRPCTankClient(cfg.AquariumGRPC)
	if err != nil {
		log.Error("aquarium grpc", "error", err)
		os.Exit(1)
	}
	defer conn.Close()

	publisher := kafkax.NewPublisher(cfg.KafkaBrokers)
	defer publisher.Close()

	redisCache := cache.NewRedis(cfg.RedisAddr, cfg.RedisPassword)
	defer redisCache.Close()
	if err := redisCache.Ping(ctx); err != nil {
		log.Error("redis required", "error", err)
		os.Exit(1)
	}

	router := shard.MustRouter(cfg.ShardCount)
	svc := schedule.NewService(
		pgstore.New(pools),
		tankClient,
		schedule.KafkaTaskPublisher{Pub: publisher},
		router,
		clock.System{},
		redisCache,
		cfg.CacheTTL,
	)

	go func() {
		backfill, cancelB := context.WithTimeout(ctx, 15*time.Second)
		defer cancelB()
		tanks, err := tankClient.ListTanks(backfill, "demo")
		if err != nil {
			log.Warn("backfill list tanks", "error", err)
			return
		}
		for _, t := range tanks {
			if err := svc.HandleTankCreated(backfill, t.ID); err != nil {
				log.Warn("backfill schedules", "tank", t.ID, "error", err)
			}
		}
		log.Info("backfill done", "tanks", len(tanks))
	}()

	handler := schedule.HandleEnvelope(svc, log)
	consumers := []*kafkax.Consumer{
		kafkax.NewConsumer(cfg.KafkaBrokers, "schedule-service", events.TopicTankCreated, handler, log),
		kafkax.NewConsumer(cfg.KafkaBrokers, "schedule-service-due", events.TopicTaskDue, handler, log),
		kafkax.NewConsumer(cfg.KafkaBrokers, "schedule-service-done", events.TopicTaskCompleted, handler, log),
	}
	for _, c := range consumers {
		c := c
		go func() {
			if err := c.Run(ctx); err != nil && ctx.Err() == nil {
				log.Error("consumer", "error", err)
			}
		}()
	}
	defer func() {
		for _, c := range consumers {
			_ = c.Close()
		}
	}()

	go func() {
		t := time.NewTicker(cfg.ScanInterval)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if _, err := svc.ScanDue(ctx); err != nil {
					log.Error("scan due", "error", err)
				}
			}
		}
	}()

	grpcSrv := grpc.NewServer()
	schedulev1.RegisterScheduleServiceServer(grpcSrv, schedule.NewGRPC(svc))
	lis, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		log.Error("grpc listen", "error", err)
		os.Exit(1)
	}
	go func() {
		log.Info("gRPC listening", "addr", cfg.GRPCAddr)
		if err := grpcSrv.Serve(lis); err != nil {
			log.Error("grpc serve", "error", err)
		}
	}()

	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.RealIP, middleware.Logger, middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"*"},
	}))
	r.Mount("/", schedule.NewHTTP(svc).Routes())
	path := os.Getenv("OPENAPI_PATH")
	if path == "" {
		path = "api/openapi.yaml"
	}
	r.Get("/openapi.yaml", func(w http.ResponseWriter, req *http.Request) {
		http.ServeFile(w, req, path)
	})

	httpSrv := &http.Server{Addr: cfg.HTTPAddr, Handler: r}
	go func() {
		log.Info("HTTP listening", "addr", cfg.HTTPAddr)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("http", "error", err)
		}
	}()

	<-ctx.Done()
	shutdown, c := context.WithTimeout(context.Background(), 5*time.Second)
	defer c()
	_ = httpSrv.Shutdown(shutdown)
	grpcSrv.GracefulStop()
}
