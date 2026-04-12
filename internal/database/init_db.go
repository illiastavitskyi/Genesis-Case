package database

import (
	"database/sql"
	"log"
	"os"
	"path/filepath"
	"sort"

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

func CreateTables(db *sql.DB) error {
	matches, err := filepath.Glob("migrations/*.up.sql")
	if err != nil {
		log.Println("can't find migrations", err)
		return err
	}
	sort.Strings(matches)

	for _, match := range matches {
		tables, err := os.ReadFile(match)
		if err != nil {
			log.Println("can't read migration", match, err)
			return err
		}

		_, err = db.Exec(string(tables))
		if err != nil {
			log.Println("can't execute migration", match, err)
			return err
		}
		log.Println("executed migration:", match)
	}

	log.Println("all tables created / migrations run")
	return nil

}
