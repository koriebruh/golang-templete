package config

import (
	"fmt"
	"github.com/sirupsen/logrus"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"time"
)

type logrusWriter struct {
	Logger *logrus.Logger
}

func (l *logrusWriter) Printf(message string, args ...interface{}) {
	l.Logger.Infof(message, args...)
}

func NewGormDB(cfg *Config, log *logrus.Logger) *gorm.DB {
	var db *gorm.DB
	var err error

	// GORM Logger
	gormLogger := logger.New(&logrusWriter{Logger: log}, logger.Config{
		SlowThreshold:             time.Second * 5,
		Colorful:                  false,
		IgnoreRecordNotFoundError: true,
		ParameterizedQueries:      true,
		LogLevel:                  logger.Info,
	})

	// MySQL Connection
	if cfg.MySQL.Enabled {
		dsn := fmt.Sprintf(
			"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			cfg.MySQL.User,
			cfg.MySQL.Password,
			cfg.MySQL.Host,
			cfg.MySQL.Port,
			cfg.MySQL.Name,
		)

		db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{Logger: gormLogger})
		if err != nil {
			log.Fatalf("❌ MySQL connection failed: %v", err)
		}

		sqlDB, _ := db.DB()
		sqlDB.SetMaxOpenConns(cfg.MySQL.MaxOpenConns)
		sqlDB.SetMaxIdleConns(cfg.MySQL.MaxIdleConns)
		sqlDB.SetConnMaxLifetime(cfg.MySQL.ConnMaxLifetime)

		if err := sqlDB.Ping(); err != nil {
			log.Fatalf("❌ MySQL ping failed: %v", err)
		}

		log.Printf("✅ MySQL connected: %s@%s:%s/%s", cfg.MySQL.User, cfg.MySQL.Host, cfg.MySQL.Port, cfg.MySQL.Name)
		return db
	}

	// PostgresSQL Connection
	if cfg.Postgres.Enabled {
		dsn := fmt.Sprintf(
			"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=Asia/Jakarta",
			cfg.Postgres.Host,
			cfg.Postgres.User,
			cfg.Postgres.Password,
			cfg.Postgres.Name,
			cfg.Postgres.Port,
			cfg.Postgres.SSLMode,
		)

		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: gormLogger})
		if err != nil {
			log.Fatalf("❌ PostgreSQL connection failed: %v", err)
		}

		sqlDB, _ := db.DB()
		sqlDB.SetMaxOpenConns(cfg.Postgres.MaxOpenConns)
		sqlDB.SetMaxIdleConns(cfg.Postgres.MaxIdleConns)
		sqlDB.SetConnMaxLifetime(cfg.Postgres.ConnMaxLifetime)

		if err := sqlDB.Ping(); err != nil {
			log.Fatalf("❌ PostgreSQL ping failed: %v", err)
		}

		log.Printf("✅ PostgreSQL connected: %s@%s:%s/%s", cfg.Postgres.User, cfg.Postgres.Host, cfg.Postgres.Port, cfg.Postgres.Name)
		return db
	}

	log.Fatal("❌ No database enabled!")
	return nil
}
