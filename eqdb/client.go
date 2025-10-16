package eqdb

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

// Client represents a connection to the EQ emulator database
type client struct {
	db *sql.DB
}

// New creates a new database client
func New(db *sql.DB) (*client, error) {
	// Test the connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &client{db: db}, nil
}

// GetDB returns the underlying database connection (for direct queries if needed)
func (c *client) GetDB() *sql.DB {
	return c.db
}
