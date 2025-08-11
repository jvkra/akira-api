package services

import (
	"time"

	"github.com/jvkra/akira-api/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewDatabaseService(config config.AppConfig) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(config.DBConfig.DSN),
		&gorm.Config{
			SkipDefaultTransaction: true,
			PrepareStmt:            true,
		},
	)

	if err != nil {
		return nil, err
	}

	dbInstance, err := db.DB()

	if err != nil {
		return nil, err
	}

	dbInstance.SetMaxOpenConns(config.DBConfig.MaxOpenConns)
	dbInstance.SetMaxIdleConns(int(config.DBConfig.MaxIdleConns))
	dbInstance.SetConnMaxLifetime(time.Duration(
		config.DBConfig.MaxConnLifetime,
	))

	return db, nil
}
