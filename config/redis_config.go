package config

import (
	"fmt"
	"strconv"
	"time"
)

const (
	defaultPoolSize    uint64 = 50
	defaultConnTimeout uint64 = 5
)

type RedisConfig struct {
	DSN         string
	PoolSize    uint32
	ConnTimeout time.Duration
}

func NewRedisConfig(dsn string, poolSize string, timeout string) (*RedisConfig, error) {
	var err error
	var connPoolSize uint64 = defaultPoolSize
	var connTimeout uint64 = defaultConnTimeout

    if dsn == "" {
        return nil, fmt.Errorf("EnvironError: Redis DSN is invalid.")
    }

	if poolSize != "" {
		connPoolSize, err = strconv.ParseUint(poolSize, 10, 32)

		if err != nil {
			return nil, err
		}
	}

	if timeout != "" {
		connTimeout, err = strconv.ParseUint(timeout, 10, 32)

		if err != nil {
			return nil, err
		}
	}

	return &RedisConfig{
		DSN:         dsn,
		PoolSize:    uint32(connPoolSize),
		ConnTimeout: time.Duration(connTimeout),
	}, nil
}
