package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func Connect() {
	dsn := fmt.Sprintf(
		"postgresql://%s:%s@%s:%s/%s?sslmode=disable",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)

	var err error
	DB, err = sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal("เชื่อมต่อ Database ไม่ได้:", err)
	}

	err = DB.Ping()
	if err != nil {
		log.Fatal("Database ไม่ตอบสนอง:", err)
	}

	log.Println("เชื่อมต่อ Database สำเร็จ!")
}
