package db

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Driver wraps a GORM database connection.
type Driver struct {
	db gorm.DB
}

// NewDriver opens a PostgreSQL connection using the provided config.
func NewDriver(config *DriverConfig) (*Driver, error) {
	dsn := config.createDSN()

	conn, err := gorm.Open(
		postgres.New(postgres.Config{
			DriverName: config.DriverName,
			DSN:        dsn,
		}),
		&gorm.Config{},
	)
	if err != nil {
		return nil, err
	}

	return &Driver{db: *conn}, nil
}

// CheckConnection returns true if the database is reachable.
func (d *Driver) CheckConnection() bool {
	var version string
	return d.db.Raw("SELECT version()").Scan(&version).Error == nil
}
