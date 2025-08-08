package main

import (
	"fmt"
	"net/http"
	"teste-project/internal/config"
	"teste-project/internal/stadium"
	"teste-project/internal/club"
	"teste-project/internal/match"
)

func main() {
	const port = ":8080"

	databaseConfig := config.DatabaseConfig{
		Username:     "root",
		Password:     "12345678",
		Host:         "localhost",
		Port:         "3306",
		DatabaseName: "soccer_match",
		Database:     "mysql"}

	config.ConnectDatabase(databaseConfig)

	stadium.StartController()
	club.StartController()
	match.StartController()

	httpListen := http.ListenAndServe(port, nil)

	if httpListen.Error() != "" {
		fmt.Println(httpListen)
	}

}