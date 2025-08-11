package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/alexedwards/argon2id"
	"github.com/joho/godotenv"
)

type environ uint64

const (
	DEV environ = iota
	PROD
	TEST
)

type AppConfig struct {
	Host          string
	Environment   string
	DBConfig      DatabaseConfig
	HashConfig    argon2id.Params
	ConcurrConfig ConcurrencyConfig
	RedisConfig   RedisConfig
}

func LoadConfig() (*AppConfig, error) {
	godotenv.Load()

	dbCfg, err := NewDatabaseConfig(
		os.Getenv("DATABASE_URL"),
		os.Getenv("DATABASE_QUERY_TIMEOUT"),
		os.Getenv("DATABASE_IDLE_CONNS"),
		os.Getenv("DATABASE_OPEN_CONNS"),
		os.Getenv("DATABASE_CONN_LIFETIME"),
	)

	if err != nil {
		return nil, err
	}

	hashCfg, err := NewArgon2Config(
		os.Getenv("ARGON2_ITER"),
		os.Getenv("ARGON2_MEMORY"),
		os.Getenv("ARGON2_THREADS"),
		os.Getenv("ARGON2_KEY_LEN"),
		os.Getenv("ARGON2_SALT_LEN"),
	)

	if err != nil {
		return nil, err
	}

	concurrCfg, err := NewConcurrencyConfig(os.Getenv("CONCURR_MAX_WORKERS"))

	if err != nil {
		return nil, err
	}

	redisCfg, err := NewRedisConfig(
		os.Getenv("REDIS_DSN"),
		os.Getenv("REDIS_POOL_SIZE"),
		os.Getenv("REDIS_CONN_TIMEOUT"),
	)

	if err != nil {
		return nil, err
	}

	environ := validateEnviron(os.Getenv("APP_ENV"))

	if environ == "N/A" {
		return nil, fmt.Errorf("EnvironError: Invalid environment.")
	}

	return &AppConfig{
		Host:          os.Getenv("APP_URL"),
		Environment:   environ,
		DBConfig:      *dbCfg,
		HashConfig:    *hashCfg,
		RedisConfig:   *redisCfg,
		ConcurrConfig: *concurrCfg,
	}, nil
}

func validateEnviron(env string) string {
	switch strings.ToUpper(env) {
	case "DEV":
		return "Development"
	case "PROD":
		return "Production"
	case "TESTING":
		return "Testing"
	default:
		return "N/A"
	}
}
