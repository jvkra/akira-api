package config

import (
	"strconv"

	"github.com/alexedwards/argon2id"
)

const (
	maxHashIter    int64 = 2
	maxHashMemory  int64 = 65536
	maxHashThreads int64 = 2
	maxHashKeyLen  int64 = 32
	maxHashSaltLen int64 = 16
)

func NewArgon2Config(
	iter string,
	memory string,
	threads string,
	keyLen string,
	saltLen string,
) (*argon2id.Params, error) {
	var err error

	var hIter int64 = maxHashIter
	var hMem int64 = maxHashMemory
	var hThreads int64 = maxHashThreads
	var hKeyLen int64 = maxHashKeyLen
	var hSaltLen int64 = maxHashSaltLen

	if iter != "" {
		hIter, err = strconv.ParseInt(iter, 10, 32)

		if err != nil {
			return nil, err
		}
	}

	if memory != "" {
		hMem, err = strconv.ParseInt(memory, 10, 32)

		if err != nil {
			return nil, err
		}
	}

	if threads != "" {
		hThreads, err = strconv.ParseInt(threads, 10, 8)

		if err != nil {
			return nil, err
		}
	}

	if keyLen != "" {
		hKeyLen, err = strconv.ParseInt(keyLen, 10, 32)

		if err != nil {
			return nil, err
		}
	}

	if saltLen != "" {
		hSaltLen, err = strconv.ParseInt(saltLen, 10, 32)

		if err != nil {
			return nil, err
		}
	}

	return &argon2id.Params{
		Memory:      uint32(hMem),
		Iterations:  uint32(hIter),
		SaltLength:  uint32(hSaltLen),
		KeyLength:   uint32(hKeyLen),
		Parallelism: uint8(hThreads),
	}, nil
}
