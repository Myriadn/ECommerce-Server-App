package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"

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

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	utils.Info("Shutting down server gracefully")
	dbManager.Close()
	utils.Info("Server stopped")
}
