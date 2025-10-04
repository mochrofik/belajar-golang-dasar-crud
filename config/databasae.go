package config

import (
	"database/sql"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func ConnectDB() {

	db, err := sql.Open("mysql", "root:@/belajar_golang?parseTime=true")
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Database connected")
	DB = db
}
