package db

import (
	"context"
	"fmt"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Driver wraps a GORM database connection.
type Driver struct {
	db *gorm.DB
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
		panic(fmt.Errorf("failed to open postgres connection: %w", err))
	}

	sqlDB, err := conn.DB()
	if err != nil {
		panic(fmt.Errorf("failed to initialize postgres sql db: %w", err))
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := sqlDB.PingContext(ctx); err != nil {
		panic(fmt.Errorf("failed to ping postgres: %w", err))
	}

	return &Driver{db: conn}, nil
}
