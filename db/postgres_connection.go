package db

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/lib/pq"
)

const (
	POSTGRES_URL = "POSTGRES_URL"
)

func Conn() *sql.DB {

	db, err := sql.Open("postgres", os.Getenv(POSTGRES_URL))

	if err != nil {
		log.Fatal(err)
	}
	err = db.Ping()

	if err != nil {
		log.Fatal(err)
	}

	return db
}
