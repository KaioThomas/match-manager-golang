package config

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type DatabaseConfig struct {
	Username     string
	Password     string
	Host         string
	Port         string
	DatabaseName string
	Database     string
}

var databaseConnection *sql.DB

func GetConnection() *sql.DB {
	if databaseConnection != nil {
		return databaseConnection
	}

	panic("Invalid database connection")
}

func ConnectDatabase(config DatabaseConfig) {
	urlToConnect := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s", config.Username, config.Password, config.Host, config.Port, config.DatabaseName)
	db, error := sql.Open(config.Database, urlToConnect)

	if error != nil {
		panic(error.Error())
	}

	db.SetConnMaxLifetime(time.Minute * 3)
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(10)

	fmt.Println("Successfully connected to database")

	databaseConnection = db
}
