package config

import (
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql" // The underscore means we import it for its side-effects (registering the driver)
	"github.com/jmoiron/sqlx"
)

type BookStoreDB struct {
	   *sqlx.DB
}

func ConnectDB() (*sqlx.DB, error){
	// Data Source Name (DSN) format: "username:password@tcp(127.0.0.1)/database_name"
	dsn := "root:random123@tcp(127.0.0.1:3306)/bookstore_db"
	
	// sqlx.Connect automatically opens the connection AND pings the databse to ensure it is alive
	db, err := sqlx.Connect("mysql", dsn)
	if err != nil {
		log.Fatal("Database connection failed: ", err)
	}

	fmt.Println("Successfully connected to MySQL!")
	return db, nil
}