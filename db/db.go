package db

import (
	"Hyperledger_Service/config"
	"Hyperledger_Service/models"
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitDB(cfg config.DBConfig) *gorm.DB {
	// postgres dns
	dataSourceName := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		cfg.Host,
		cfg.User,
		cfg.Password,
		cfg.Name,
		cfg.Port,
		cfg.SslMode,
	)
	gormDB, err := gorm.Open(postgres.Open(dataSourceName), &gorm.Config{})
	if err != nil {
		panic(err.Error())
	}
	// migration
	migration(gormDB)
	return gormDB
}

func migration(t *gorm.DB) {
	err := t.AutoMigrate(&models.Identity{})

	if err != nil {
		log.Fatal("table is not migrated")
	}
}
