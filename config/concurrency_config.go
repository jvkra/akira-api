package config

import "strconv"

const (
    maxConcurrWorkers uint64 = 4
)

type ConcurrencyConfig struct {
    MaxWorkers uint32
}

func NewConcurrencyConfig(workers string) (*ConcurrencyConfig, error) {
    var err error
    maxWorkers := maxConcurrWorkers

    if workers != "" {
        maxWorkers, err = strconv.ParseUint(workers, 10, 32)

        if err != nil {
            return nil, err
        }
    }

    return &ConcurrencyConfig {
        MaxWorkers: uint32(maxWorkers),
    }, nil
}
