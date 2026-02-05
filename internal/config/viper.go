package config

import (
	"fmt"
	"github.com/spf13/viper"
	"os"
)

func NewViper() *viper.Viper {
	config := viper.New()

	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "development"
	}

	config.SetConfigName(".env")
	config.SetConfigType("env")
	config.AddConfigPath("./")
	config.AddConfigPath("./../")
	config.AddConfigPath("/etc/myapp/")

	config.AutomaticEnv()

	if err := config.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			fmt.Println("⚠️  Config file not found, using environment variables only")
		} else {
			panic(fmt.Errorf("fatal error reading config file: %w", err))
		}
	} else {
		fmt.Printf("✅ Config loaded from: %s\n", config.ConfigFileUsed())
	}

	return config

}
