package config

import (
	"fmt"
	"net"

	"github.com/caarlos0/env/v10"
)

type StorageType string

const (
	StorageTypeMemory   StorageType = "memory"
	StorageTypePostgres StorageType = "postgres"
)

type (
	Config struct {
		StorageType StorageType `env:"STORAGE_TYPE" envDefault:"memory"`
		PG          PGConfig
		Server      ServerConfig
	}

	PGConfig struct {
		Host     string `env:"POSTGRES_HOST" envDefault:"localhost"`
		Port     string `env:"POSTGRES_PORT" envDefault:"5432"`
		DB       string `env:"POSTGRES_DB"   envDefault:"comments"`
		User     string `env:"POSTGRES_USER" envDefault:"postgres"`
		Password string `env:"POSTGRES_PASSWORD" envDefault:"postgres"`
		MaxConn  int32  `env:"POSTGRES_MAX_CONN"  envDefault:"10"`
	}

	ServerConfig struct {
		Port int `env:"SERVER_PORT" envDefault:"8080"`
	}
)

func (c *Config) BuildPostgresDSN() string {
	addr := net.JoinHostPort(c.PG.Host, c.PG.Port)
	return fmt.Sprintf("postgres://%s:%s@%s/%s?sslmode=disable",
		c.PG.User, c.PG.Password, addr, c.PG.DB)
}

func New() (*Config, error) {
	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return nil, fmt.Errorf("(config) parse env problems: %w", err)
	}
	if cfg.StorageType != StorageTypeMemory && cfg.StorageType != StorageTypePostgres {
		return nil, fmt.Errorf("(config) unexpected STORAGE_TYPE %q", cfg.StorageType)
	}
	return &cfg, nil
}
