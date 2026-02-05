package config

import (
	"context"
	"fmt"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
	"time"
)

type RedisClient struct {
	Client *redis.Client
	log    *logrus.Logger
}

// NewRedisClient creates a new Redis client with connection pool
func NewRedisClient(cfg RedisConfig, log *logrus.Logger) (*RedisClient, error) {
	// Check if Redis is enabled
	if !cfg.Enabled {
		log.Info("⚠️  Redis is disabled, skipping connection")
		return nil, nil
	}

	// Default values
	if cfg.PoolSize == 0 {
		cfg.PoolSize = 10
	}
	if cfg.MinIdleConns == 0 {
		cfg.MinIdleConns = 2
	}
	if cfg.MaxRetries == 0 {
		cfg.MaxRetries = 3
	}
	if cfg.DialTimeout == 0 {
		cfg.DialTimeout = 5 * time.Second
	}
	if cfg.ReadTimeout == 0 {
		cfg.ReadTimeout = 3 * time.Second
	}
	if cfg.WriteTimeout == 0 {
		cfg.WriteTimeout = 3 * time.Second
	}

	client := redis.NewClient(&redis.Options{
		Addr:         fmt.Sprintf("%s:%s", cfg.Host, cfg.Port),
		Password:     cfg.Password,
		DB:           cfg.DB,
		PoolSize:     cfg.PoolSize,
		MinIdleConns: cfg.MinIdleConns,
		MaxRetries:   cfg.MaxRetries,
		DialTimeout:  cfg.DialTimeout,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,

		// Pool timeout
		PoolTimeout: 4 * time.Second,

		// Connection age
		ConnMaxIdleTime: 5 * time.Minute,
		ConnMaxLifetime: 30 * time.Minute,
	})

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect redis: %w", err)
	}

	log.Printf("✅ Redis connected: %s:%s (DB: %d, Pool: %d, MinIdle: %d)",
		cfg.Host, cfg.Port, cfg.DB, cfg.PoolSize, cfg.MinIdleConns)

	return &RedisClient{
		Client: client,
		log:    log,
	}, nil
}

// Close closes the Redis connection
func (r *RedisClient) Close() error {
	if err := r.Client.Close(); err != nil {
		r.log.Error("Failed to close Redis connection:", err)
		return err
	}
	r.log.Info("Redis connection closed")
	return nil
}

// Ping checks if Redis is alive
func (r *RedisClient) Ping(ctx context.Context) error {
	return r.Client.Ping(ctx).Err()
}

// GetStats returns Redis pool stats
func (r *RedisClient) GetStats() *redis.PoolStats {
	return r.Client.PoolStats()
}

// --- Common Redis Operations ---

// Set sets a key-value pair with expiration
func (r *RedisClient) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return r.Client.Set(ctx, key, value, expiration).Err()
}

// Get gets a value by key
func (r *RedisClient) Get(ctx context.Context, key string) (string, error) {
	return r.Client.Get(ctx, key).Result()
}

// Delete deletes a key
func (r *RedisClient) Delete(ctx context.Context, keys ...string) error {
	return r.Client.Del(ctx, keys...).Err()
}

// Exists checks if a key exists
func (r *RedisClient) Exists(ctx context.Context, keys ...string) (bool, error) {
	result, err := r.Client.Exists(ctx, keys...).Result()
	return result > 0, err
}

// SetNX sets a key only if it doesn't exist (for distributed locks)
func (r *RedisClient) SetNX(ctx context.Context, key string, value interface{}, expiration time.Duration) (bool, error) {
	return r.Client.SetNX(ctx, key, value, expiration).Result()
}

// Increment increments a counter
func (r *RedisClient) Increment(ctx context.Context, key string) (int64, error) {
	return r.Client.Incr(ctx, key).Result()
}

// Expire sets expiration on a key
func (r *RedisClient) Expire(ctx context.Context, key string, expiration time.Duration) error {
	return r.Client.Expire(ctx, key, expiration).Err()
}
