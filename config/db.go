package config

import (
	"database/sql"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func ConnectDB() {
	dsn := "root:Chandr@0505@tcp(localhost:3306)/architect_db"

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("DB Connection Error:", err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatal("DB Not Reachable:", err)
	}

	DB = db
	log.Println("✅ Database Connected")
}
