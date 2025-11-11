package main

import (
	"database/sql"
	"log"

	server "simple-bank/api"
	db "simple-bank/db/sqlc"
	"simple-bank/utils"

	_ "github.com/lib/pq"
)

func main() {
	config, err := utils.LoadConfig(".")
	if err != nil {
		log.Fatal("could not load config ", err)
	}
	if err := config.Validate(); err != nil {
		log.Fatal(err)
	}
	conn, err := sql.Open(config.DRIVER, config.DB_URL)
	if err != nil {
		log.Fatal("Error connecting to database..", err)
	}

	store := db.NewStore(conn)
	srv := server.NewServer(store)
	if err = srv.Start(config.SERVER_ADDRESS); err != nil {
		log.Fatal("Failed to start the server", err)
	}
}
