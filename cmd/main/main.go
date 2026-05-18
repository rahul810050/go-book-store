package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/rahul810050/go-book-store/pkg/config"
	"github.com/rahul810050/go-book-store/pkg/controllers"
	"github.com/rahul810050/go-book-store/pkg/models"
	"github.com/rahul810050/go-book-store/pkg/routes"
)

func main(){
	// connect to rawDB
	rawDB, err := config.ConnectDB()
	if err != nil {
		log.Fatalf("Could not connect to database: %v", err)
	}
	defer rawDB.Close()
	// create book table
	
	bookStoreDB := &models.BookStoreDB{rawDB}

	err = models.CreateBookTable(rawDB)
	if err != nil {
		log.Fatal("Failed to initialize database schema: ", err)
	}

	bookController := &controllers.BookController{
		DB: bookStoreDB,
	}

	// chi router 
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	routes.RegisterBookStoreRoutes(r, bookController)
	http.Handle("/", r)
	fmt.Println("Server running on port 3000")
	err = http.ListenAndServe(":3000", r)
	if err != nil {
		fmt.Println("error while starting the server")
		return 
	}
}