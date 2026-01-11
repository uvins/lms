package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPConfig     HttpConfig
	DatabaseConfig DatabaseConfig

	JWTSecret []byte
}

type HttpConfig struct {
	Port string `env:"HTTP_PORT,required"`
	Host string `env:"HTTP_HOST,required"`
}

type DatabaseConfig struct {
	User     string `env:"DB_USER,required"`
	Password string `env:"DB_ASSWORD,required"`
	Host     string `env:"DB_HOST,required"`
	Port     string `env:"DB_PORT,required"`
	DbName   string `env:"DB_NAME,required"`
}

func NewConfig() (*Config, error) {
	envPath := "C:\\programming\\vedy\\backend\\vedy\\.env"

	if err := godotenv.Load(envPath); err != nil {
		return nil, err
	}

	httpConfig := HttpConfig{
		Port: os.Getenv("HTTP_PORT"),
		Host: os.Getenv("HTTP_HOST"),
	}
	databaseConfig := DatabaseConfig{
		User:     os.Getenv("DB_USER"),
		Password: os.Getenv("DB_PASSWORD"),
		Host:     os.Getenv("DB_HOST"),
		Port:     os.Getenv("DB_PORT"),
		DbName:   os.Getenv("DB_NAME"),
	}

	cfg := &Config{
		HTTPConfig:     httpConfig,
		DatabaseConfig: databaseConfig,
		JWTSecret:      []byte(os.Getenv("JWT_SECRET")),
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return cfg, nil
}

func (cfg *Config) Validate() error {
	if cfg.HTTPConfig.Port == "" {
		return fmt.Errorf("port is required")
	}
	if cfg.DatabaseConfig.User == "" {
		return fmt.Errorf("user is required")
	}
	if cfg.DatabaseConfig.Password == "" {
		return fmt.Errorf("password is required")
	}
	if cfg.DatabaseConfig.Host == "" {
		return fmt.Errorf("host is required")
	}
	if cfg.DatabaseConfig.Port == "" {
		return fmt.Errorf("port is required")
	}
	if cfg.DatabaseConfig.DbName == "" {
		return fmt.Errorf("dbname is required")
	}

	return nil
}
