package config

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func ConnectDB() {

	connStr := "postgres://postgres:12345678@localhost:5432/go_product?sslmode=disable"

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		panic(err)
	}

	log.Println("🔌 Connecting to database...")

	err = db.Ping()
	if err != nil {
		panic(err)
	}

	log.Println("✅ Database connected (PostgreSQL)")
	DB = db
}
