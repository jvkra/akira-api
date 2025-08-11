package config

import (
	"fmt"
	"strconv"
	"time"
)

const (
	defaultTimeout      int64 = 5
	defaultOpenConns    int64 = 50
	defaultIdleConns    int64 = 20
	defaultConnLifetime int64 = 5
)

type DatabaseConfig struct {
	DSN             string
	MaxIdleConns    int
	MaxOpenConns    int
	MaxConnLifetime time.Duration
	QueryTimeout    time.Duration
}

func NewDatabaseConfig(
	url string,
	timeout string,
	idleConns string,
	openConns string,
	connLifetime string,
) (*DatabaseConfig, error) {
	var err error
	var maxConnLifetime int64 = defaultConnLifetime
	var maxOpenConns int64 = defaultOpenConns
	var maxIdleConns int64 = defaultIdleConns
	var queryTimeout int64 = defaultTimeout

	if url == "" {
        return nil, fmt.Errorf("EnvironError: Datatabase DSN is invalid.")
	}

	if connLifetime != "" {
		maxConnLifetime, err = strconv.ParseInt(connLifetime, 10, 32)

		if err != nil {
			return nil, err
		}
	}

	if openConns != "" {
		maxOpenConns, err = strconv.ParseInt(openConns, 10, 32)

		if err != nil {
			return nil, err
		}
	}

	if idleConns != "" {
		maxIdleConns, err = strconv.ParseInt(idleConns, 10, 64)

		if err != nil {
			return nil, err
		}
	}

	if timeout != "" {
		queryTimeout, err = strconv.ParseInt(timeout, 10, 64)

		if err != nil {
			return nil, err
		}
	}

	return &DatabaseConfig{
		DSN:             url,
		MaxOpenConns:    maxOpenConns,
		MaxIdleConns:    maxIdleConns,
		QueryTimeout:    time.Duration(queryTimeout),
		MaxConnLifetime: time.Duration(maxConnLifetime),
	}, nil
}
