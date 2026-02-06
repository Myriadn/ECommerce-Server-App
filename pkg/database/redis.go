package database

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"
)

type RedisClient struct {
	Client    *redis.Client
	SessionDB *redis.Client
}

func NewRedisConnection(cfg *utils.RedisConfig) (*RedisClient, error) {
	ctx := context.Background()

	mainClient := redis.NewClient(&redis.Options{
		Addr:         fmt.Sprintf("%s:%s", cfg.Host, cfg.Port),
		Password:     cfg.Password,
		DB:           cfg.DB,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		PoolSize:     10,
		MinIdleConns: 5,
	})

	if err := mainClient.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis (main): %w", err)
	}

	sessionClient := redis.NewClient(&redis.Options{
		Addr:         fmt.Sprintf("%s:%s", cfg.Host, cfg.Port),
		Password:     cfg.Password,
		DB:           cfg.SessionDB,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		PoolSize:     10,
		MinIdleConns: 5,
	})

	if err := sessionClient.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis (session): %w", err)
	}

	utils.Info("Redis connected successfully",
		zap.Int("main_db", cfg.DB),
		zap.Int("session_db", cfg.SessionDB),
	)

	return &RedisClient{
		Client:    mainClient,
		SessionDB: sessionClient,
	}, nil
}

func (r *RedisClient) Close() error {
	utils.Info("Closing Redis connections")

	if err := r.Client.Close(); err != nil {
		return fmt.Errorf("failed to close main Redis: %w", err)
	}
	if err := r.SessionDB.Close(); err != nil {
		return fmt.Errorf("failed to close session Redis: %w", err)
	}
	return nil
}

func (r *RedisClient) HealthCheck(ctx context.Context) error {
	if err := r.Client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("main Redis unhealthy: %w", err)
	}
	if err := r.SessionDB.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("session Redis unhealthy: %w", err)
	}
	return nil
}

func (r *RedisClient) GetMainClient() *redis.Client {
	return r.Client
}

func (r *RedisClient) GetSessionClient() *redis.Client {
	return r.SessionDB
}

func (r *RedisClient) FlushSession(ctx context.Context) error {
	return r.SessionDB.FlushDB(ctx).Err()
}

func (r *RedisClient) GetStats(ctx context.Context) map[string]any {
	mainStats := r.Client.PoolStats()
	sessionStats := r.SessionDB.PoolStats()

	return map[string]any{
		"main": map[string]any{
			"hits":       mainStats.Hits,
			"misses":     mainStats.Misses,
			"timeouts":   mainStats.Timeouts,
			"total_conn": mainStats.TotalConns,
			"idle_conn":  mainStats.IdleConns,
		},
		"session": map[string]any{
			"hits":       sessionStats.Hits,
			"misses":     sessionStats.Misses,
			"timeouts":   sessionStats.Timeouts,
			"total_conn": sessionStats.TotalConns,
			"idle_conn":  sessionStats.IdleConns,
		},
	}
}
