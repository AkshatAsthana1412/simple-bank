package main

import (
	"database/sql"
	"log"

	server "simple-bank/api"
	db "simple-bank/db/sqlc"

	_ "github.com/lib/pq"
)

const (
	DB_URL         = "postgresql://root:secret@localhost:5432/simple_bank?sslmode=disable"
	DRIVER         = "postgres"
	SERVER_ADDRESS = "0.0.0.0:8080"
)

func main() {
	conn, err := sql.Open(DRIVER, DB_URL)
	if err != nil {
		log.Fatal("Error connecting to database..", err)
	}

	store := db.NewStore(conn)
	srv := server.NewServer(store)
	if err = srv.Start(SERVER_ADDRESS); err != nil {
		log.Fatal("Failed to start the server", err)
	}
}
