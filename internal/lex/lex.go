package lex

import (
	"fmt"

	"github.com/liy36z/lex/internal/lex/config"
	"github.com/liy36z/vela/database/mysql/connect"
)

func Start(c *config.Config) error {
	dbcli, err := connect.Open(c.Database)
	if err != nil {
		return fmt.Errorf("connect to database failed: %w", err)
	}

	return dbcli.Ping()
}
