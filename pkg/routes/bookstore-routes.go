package routes


import (
	"github.com/go-chi/chi/v5"
	"github.com/rahul810050/go-book-store/pkg/controllers"
)

var RegisterBookStoreRoutes = func(router *chi.Mux, bookController *controllers.BookController){
	router.Post("/book/", bookController.CreateBook)
	router.Get("/book/", bookController.GetBook)
	router.Get("/book/{bookId}", bookController.GetBookById)
	router.Put("/book/{bookId}", bookController.UpdateBook)
	router.Delete("/book/{bookId}", bookController.DeleteBook)
}