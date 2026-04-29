package db

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Driver struct {
	db gorm.DB
}

func NewDriver(config *DriverConfig) (*Driver, error) {
	dsn := config.createDSN()

	db, err := gorm.Open(
		postgres.New(postgres.Config{
			DriverName: config.DriverName,
			DSN:        dsn,
		}),
		&gorm.Config{
			// Logger: logger.Default.LogMode(logger.Silent),
		},
	)

	if err != nil {
		return nil, err
	}

	return &Driver{
		db: *db,
	}, nil
}

func (d *Driver) CheckConnection() bool {
	var version string
	if err := d.db.Raw("SELECT version()").Scan(&version).Error; err != nil {
		return false
	}
	return true
}
