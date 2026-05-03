package db

import "fmt"

// DriverConfig holds PostgreSQL connection parameters.
type DriverConfig struct {
	Username, Password, Host, Port, DBName string
	DriverName                             string
}

func (c *DriverConfig) createDSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		c.Host, c.Port, c.Username, c.Password, c.DBName,
	)
}
