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

	"github.com/aquariumcare/planner/internal/aquarium"
	"github.com/aquariumcare/planner/internal/aquarium/pgstore"
	"github.com/aquariumcare/planner/internal/pkg/cache"
	"github.com/aquariumcare/planner/internal/pkg/clock"
	"github.com/aquariumcare/planner/internal/pkg/config"
	kafkax "github.com/aquariumcare/planner/internal/pkg/kafka"
	"github.com/aquariumcare/planner/internal/pkg/migrate"
	"github.com/aquariumcare/planner/internal/pkg/shard"
	"github.com/aquariumcare/planner/internal/pkg/sqlutil"
	aquariumv1 "github.com/aquariumcare/planner/internal/pb/aquariumv1"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"google.golang.org/grpc"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(log)
	cfg := config.FromEnv("aquarium-service")
	log.Info("starting", "service", cfg.ServiceName, "http", cfg.HTTPAddr, "grpc", cfg.GRPCAddr, "redis", cfg.RedisAddr)
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	log.Info("connecting postgres shards", "count", len(cfg.PostgresDSNs))
	pools, rawPools, err := sqlutil.ConnectPools(ctx, cfg.PostgresDSNs)
	if err != nil {
		log.Error("postgres", "error", err)
		os.Exit(1)
	}
	log.Info("postgres ready")
	defer func() {
		for _, p := range rawPools {
			p.Close()
		}
	}()

	migDir := os.Getenv("AQUARIUM_MIGRATIONS")
	if migDir == "" {
		migDir = "migrations/aquarium"
	}
	if err := migrate.Apply(ctx, pools, migDir); err != nil {
		log.Error("migrate", "error", err)
		os.Exit(1)
	}

	router := shard.MustRouter(cfg.ShardCount)
	redisCache := cache.NewRedis(cfg.RedisAddr, cfg.RedisPassword)
	defer redisCache.Close()
	if err := redisCache.Ping(ctx); err != nil {
		log.Error("redis required", "error", err)
		os.Exit(1)
	}

	publisher := kafkax.NewPublisher(cfg.KafkaBrokers)
	defer publisher.Close()

	svc := aquarium.NewService(
		pgstore.New(pools),
		redisCache,
		aquarium.KafkaTankPublisher{Pub: publisher},
		router,
		clock.System{},
		cfg.CacheTTL,
	)

	grpcSrv := grpc.NewServer()
	aquariumv1.RegisterAquariumServiceServer(grpcSrv, aquarium.NewGRPC(svc))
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
	r.Mount("/", aquarium.NewHTTP(svc).Routes())
	serveOpenAPI(r)

	httpSrv := &http.Server{Addr: cfg.HTTPAddr, Handler: r}
	go func() {
		log.Info("HTTP listening", "addr", cfg.HTTPAddr)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("http", "error", err)
		}
	}()

	if cfg.SeedOnStart {
		go func() {
			seedCtx, cancelSeed := context.WithTimeout(ctx, 20*time.Second)
			defer cancelSeed()
			if _, err := aquarium.SeedDemo(seedCtx, svc, router, time.Now().UTC()); err != nil {
				log.Warn("seed", "error", err)
			} else {
				log.Info("demo tanks seeded")
			}
		}()
	}

	<-ctx.Done()
	shutdown, c := context.WithTimeout(context.Background(), 5*time.Second)
	defer c()
	_ = httpSrv.Shutdown(shutdown)
	grpcSrv.GracefulStop()
}

func serveOpenAPI(r chi.Router) {
	path := os.Getenv("OPENAPI_PATH")
	if path == "" {
		path = "api/openapi.yaml"
	}
	r.Get("/openapi.yaml", func(w http.ResponseWriter, req *http.Request) {
		http.ServeFile(w, req, path)
	})
	r.Get("/docs", func(w http.ResponseWriter, req *http.Request) {
		http.Redirect(w, req, "/docs/", http.StatusFound)
	})
}
