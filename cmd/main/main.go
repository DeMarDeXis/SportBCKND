package main

import (
	"context"
	"errors"
	"flag"
	_ "github.com/DeMarDeXis/VProj/docs"
	"github.com/DeMarDeXis/VProj/internal/httpHandler/handler"
	"github.com/DeMarDeXis/VProj/internal/service"
	"github.com/DeMarDeXis/VProj/internal/storage"
	"github.com/DeMarDeXis/VProj/internal/storage/postgres"
	"github.com/DeMarDeXis/VProj/pkg/config"
	"github.com/DeMarDeXis/VProj/pkg/lib/logger/handler/slogpretty"
	_ "github.com/lib/pq"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

const (
	envLocal       = "local"
	envDevelopment = "dev"
	envProduction  = "prod"
)

// @title SportThunder API
// @version 1.0
// @description This is a sport teams API server. [NHL, NBA, NFL, MLB]
// @host localhost:8080
// @BasePath /
// @schemes http

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter JWT token with prefix "Bearer ", example: "Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
func main() {
	// ParseFlag
	var configPath = flag.String("config", "", "Path to config file(ex: -config=config/**configName**.yaml")
	flag.Parse()

	// Init config
	cfg := config.InitConfig(*configPath)

	// Init/Check logg
	logg := setupLogger(cfg.Env)
	logg.Info("Project was launched", slog.String("env", cfg.Env))

	//Init db
	db, err := postgres.New(postgres.StorageConfig{
		Host:     cfg.StorageConfig.Host,
		Port:     cfg.StorageConfig.Port,
		Username: cfg.StorageConfig.Username,
		Password: cfg.StorageConfig.Password,
		DBName:   cfg.StorageConfig.DBName,
		SSLMode:  cfg.StorageConfig.SSLMode,
	}, logg)
	if err != nil {
		logg.Error("failed to init db", slog.Any("error", err))
		os.Exit(1)
	}

	// Init methods for all layers in app
	storageInit := storage.NewStorage(db)
	logg.Debug("db connected",
		slog.String("host", cfg.StorageConfig.Host),
		slog.String("port", cfg.StorageConfig.Port),
		slog.String("username", cfg.StorageConfig.Username),
		slog.String("dbname", cfg.StorageConfig.DBName),
		slog.String("sslmode", cfg.StorageConfig.SSLMode),
		slog.String("env", cfg.Env))

	services := service.NewService(storageInit)
	logg.Debug("service created")

	handlers := handler.NewHandler(services, logg)
	logg.Debug("handler created")

	srv := http.Server{
		Addr:         cfg.Address + ":" + strconv.Itoa(cfg.HTTPServer.Port),
		Handler:      handlers.InitRoutes(logg),
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	}

	go func() {
		logg.Debug("server is listening", slog.String("address", cfg.Address+":"+strconv.Itoa(cfg.HTTPServer.Port)))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logg.Error("failed to start server", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logg.Info("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logg.Error("server forced to shutdown", err)
	}

	if err := db.Close(); err != nil {
		logg.Error("failed to close db connection", err)
	} else {
		logg.Info("db connection closed")
	}

	logg.Info("server exiting")
}

func setupLogger(env string) *slog.Logger {
	var log *slog.Logger
	switch env {
	case envLocal:
		log = setupPrettySlog()
	case envDevelopment:
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
		)
	case envProduction:
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	}

	return log
}

func setupPrettySlog() *slog.Logger {
	opts := slogpretty.PrettyHandlersOptions{
		SlogOpts: &slog.HandlerOptions{
			Level: slog.LevelDebug,
		},
	}

	handlerLog := opts.NewPrettyHandler(os.Stdout)

	return slog.New(handlerLog)
}

// TODO: Think about errores when the query is empty. GET TEAMS IN STORAGE (13.06.2025) // check it

// TODO: dev/prod aren't debugged (23.10.2025)
// TODO: fix env_prod (.env)

// TODO[MAIN]: make the getter request_list_admins with "limit"

// TODO: in SrvTTVGo\internal\service\auth.go may be error "empty env value"
//		i should fix it making a check for empty env value
