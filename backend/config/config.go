package config

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func InitDB() {
	host := "127.0.0.1"
	port := "3306"
	user := "root"
	password := ""
	dbname := "books"

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=true",
		user, password, host, port, dbname)

	log.Printf("Connecting to database: %s@%s:%s/%s", user, host, port, dbname)

	var err error
	DB, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatal("Failed to ping database:", err)
	}

	// Kiểm tra bảng book_rentals
	var count int
	err = DB.QueryRow("SELECT COUNT(*) FROM book_rentals").Scan(&count)
	if err != nil {
		log.Printf("Warning: Cannot count book_rentals: %v", err)
	} else {
		log.Printf("Found %d rentals in book_rentals table", count)
	}

	// Kiểm tra bảng rental_items
	err = DB.QueryRow("SELECT COUNT(*) FROM rental_items").Scan(&count)
	if err != nil {
		log.Printf("Warning: Cannot count rental_items: %v", err)
	} else {
		log.Printf("Found %d items in rental_items table", count)
	}

	DB.SetMaxOpenConns(25)
	DB.SetMaxIdleConns(5)

	log.Println("Database connected successfully")
}
