package db

import (
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
)

func Open(driver, dsn string) (*gorm.DB, error) {
	switch driver {
	case "sqlserver":
		return gorm.Open(sqlserver.Open(dsn), &gorm.Config{})
	case "postgres":
		return gorm.Open(postgres.Open(dsn), &gorm.Config{})
	default:
		return nil, fmt.Errorf("unsupported db driver: %s", driver)

	}
}
