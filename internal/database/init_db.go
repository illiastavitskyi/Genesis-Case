package database

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func DatabaseInitializer() (*sql.DB, error) {

	dbUrl := os.Getenv("DATABASE_URL")
	conn, err := sql.Open("pgx", dbUrl)

	if err != nil {
		log.Println("can't connect to db", err)
		return nil, err
	}

	log.Println("succesfully connected to db")

	err = conn.Ping()

	if err != nil {
		log.Println("can't ping db", err)
		return nil, err
	}

	log.Println("pinged db")
	return conn, nil
}
