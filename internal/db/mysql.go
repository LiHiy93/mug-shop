package db

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

func NewMySQL() (*sql.DB, error) {
	dsn := "root:Qwerty123!@tcp(127.0.0.1:3306)/mug_shop?parseTime=true&charset=utf8mb4"

	database, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("sql.Open error: %w", err)
	}

	err = database.Ping()
	if err != nil {
		return nil, fmt.Errorf("database.Ping error: %w", err)
	}

	return database, nil
}
