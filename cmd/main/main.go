package main

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/rahul810050/go-book-store/pkg/routes"
)

func main(){
	r := chi.NewRouter()

	routes.RegisterBookStoreRoutes(r)
	fmt.Println("Server running on port 3000")
	err := http.ListenAndServe(":3000", r)
	if err != nil {
		fmt.Println("error while starting the server")
		return 
	}

}