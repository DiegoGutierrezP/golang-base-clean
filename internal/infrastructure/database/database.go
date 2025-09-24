package database

import (
	"fmt"
	"msa-auth-mfa/internal/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewDatabase(conf *config.Config) *gorm.DB {

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%d sslmode=%s",
		conf.Db.Host,
		conf.Db.User,
		conf.Db.Password,
		conf.Db.DBName,
		conf.Db.Port,
		conf.Db.SSLMode,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(fmt.Sprintf("failed to connect database: %v", err))
	}

	return db
}
