package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"

	"project-app-ecommerce-golang-tim-ubuntu/cmd"
	"project-app-ecommerce-golang-tim-ubuntu/internal/data"
	"project-app-ecommerce-golang-tim-ubuntu/internal/data/repository"
	"project-app-ecommerce-golang-tim-ubuntu/internal/wire"
	"project-app-ecommerce-golang-tim-ubuntu/pkg/database"
	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"
)

func main() {
	cfg, err := utils.LoadConfig()
	if err != nil {
		panic("Failed to load config: " + err.Error())
	}

	if err := utils.InitLogger(cfg.App.Env); err != nil {
		panic("Failed to initialize logger: " + err.Error())
	}
	defer utils.Sync()

	utils.Info("Starting application",
		zap.String("name", cfg.App.Name),
		zap.String("env", cfg.App.Env),
		zap.String("port", cfg.App.Port),
	)

	dbManager, err := database.NewManager(cfg)
	if err != nil {
		utils.Fatal("Failed to initialize databases", zap.Error(err))
	}
	defer dbManager.Close()

	ctx := context.Background()
	if err := dbManager.HealthCheck(ctx); err != nil {
		utils.Fatal("Database health check failed", zap.Error(err))
	}

	utils.Info("All database connections are healthy")

	if err := data.AutoMigrate(dbManager.Postgres.GetDB()); err != nil {
		utils.Fatal("Failed to run migrations", zap.Error(err))
	}

	if cfg.App.Env == "development" {
		if err := data.Seed(dbManager.Postgres.GetDB()); err != nil {
			utils.Fatal("Failed to run seeders", zap.Error(err))
		}
	}

	// Initialize repository
	repo := repository.NewRepository(
		dbManager.Postgres.GetDB(),
		dbManager.Redis.GetMainClient(),
		dbManager.Redis.GetSessionClient(),
	)

	// Wire all routes with dependency injection
	router := wire.Wiring(repo, cfg, dbManager.Postgres.GetDB())

	// Create and run server
	server := cmd.NewServer(router, cfg)

	go func() {
		if err := server.Run(); err != nil {
			utils.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	utils.Info("Shutting down application")
	server.Shutdown(ctx)
	dbManager.Close()
	utils.Info("Application stopped gracefully")
}
