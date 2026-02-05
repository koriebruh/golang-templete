package config

import (
	"fmt"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/koriebruh/internal/handler/http"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

type BootstrapConfig struct {
	DB       *gorm.DB
	App      *fiber.App
	Log      *logrus.Logger
	Validate *validator.Validate
	Config   *viper.Viper
	Redis    *RedisClient
}

type Injection struct {
	HealthHandle *http.HealthHandler
}

func Bootstrap() (*BootstrapConfig, Injection) {
	cfg := Load()
	redisClient, err := NewRedisClient(cfg.Redis, NewLogger(cfg))
	if err != nil {
		panic(fmt.Sprintf("Failed to connect to Redis: %v", err))
	}
	bs := BootstrapConfig{
		DB:       NewGormDB(cfg, NewLogger(cfg)),
		App:      NewFiber(cfg),
		Log:      NewLogger(cfg),
		Validate: NewValidator(cfg),
		Config:   NewViper(),
		Redis:    redisClient,
	}

	// HANDLERS
	Health := http.NewHealthHandler(bs.DB, bs.Redis.Client, bs.Log)

	injection := Injection{
		HealthHandle: Health,
	}

	return &bs, injection
}

func RunApplicationContext() {
	bs, r := Bootstrap()
	cfg := Load()
	app := bs.App
	// INJECTION

	// MIDDLEWARE

	// ROUTE
	bs.App.Get("/health", r.HealthHandle.Health)

	// WEB SERVER
	bs.Log.Fatal(app.Listen(fmt.Sprintf(":%s", cfg.App.Port)))
}
