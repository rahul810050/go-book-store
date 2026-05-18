package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/rahul810050/go-book-store/pkg/models"
	"github.com/rahul810050/go-book-store/pkg/utils"
)



type BookController struct {
	DB *models.BookStoreDB
}

func (c *BookController) GetBook(res http.ResponseWriter, req *http.Request){
	res.Header().Set("Content-Type", "application/json")
	books, err := c.DB.GetAllBooks()
	if err != nil {
		res.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(res).Encode(map[string]string{
			"error": "Failed to fetch books",
		})
		return
	}

	// for successful JSON response
	res.WriteHeader(http.StatusOK)
	json.NewEncoder(res).Encode(books)
}

func (c *BookController) GetBookById(res http.ResponseWriter, req *http.Request){
	res.Header().Set("Content-Type", "application/json")
	idString := req.URL.Path[len("/book/"):]
	id, err := strconv.Atoi(idString)
	if err != nil {
		http.Error(res, "Invalid book ID", http.StatusBadRequest)
		return
	}
	book, err := c.DB.GetBookById(id)
	if err != nil {
		res.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(res).Encode(map[string]interface{}{
			"message": "Book not found",
			"error": err,
		})
		return
	}
	res.WriteHeader(http.StatusOK)
	json.NewEncoder(res).Encode(map[string]models.Book{
		"book": book,
	})
}


func (c *BookController) CreateBook(res http.ResponseWriter, req *http.Request){
	res.Header().Set("Content-Type", "application/json")
	var newBook models.Book
	err := utils.ParseBody(req, &newBook)
	if err != nil {
		res.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(res).Encode(map[string]string{
			"error": "Invalid JSON data",
		})
		return
	}

	err = c.DB.CreateBook(newBook)
	if err != nil {
		res.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(res).Encode(map[string]string{
			"error": "Failed to create book",
		})
		return
	}
	res.WriteHeader(http.StatusOK)
	json.NewEncoder(res).Encode(map[string]interface{}{
		"message": "Book created successfully",
		"book": newBook,
	})
}


func (c *BookController) UpdateBook(res http.ResponseWriter, req *http.Request){
	res.Header().Set("Content-Type", "application/json")
	idString := req.URL.Path[len("/book/"):]
	id, err := strconv.Atoi(idString)
	if err != nil {
		http.Error(res, "ID invalid", http.StatusBadRequest)
		return
	}
	var updateBook models.Book
	err = utils.ParseBody(req, &updateBook)
	if err != nil {
		res.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(res).Encode(map[string]string{
			"error": "Invalid JSON data",
		})
	}

	book, err := c.DB.UpdateBook(id, updateBook)
	if err != nil {
		res.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(res).Encode(map[string]string{
			"error": "Failed to update Book",
		})
		return
	}
	res.WriteHeader(http.StatusOK)
	json.NewEncoder(res).Encode(map[string]interface{}{
		"message": "Book updated successfully",
		"book": book,
	})
}


func (c *BookController) DeleteBook(res http.ResponseWriter, req *http.Request){
	res.Header().Set("Content-Type", "application/json")
	idString := req.URL.Path[len("/book/"):]
	id, err := strconv.Atoi(idString)
	if err != nil {
		http.Error(res, "Invalid ID", http.StatusBadRequest)
		return
	}
	deletedBook, err := c.DB.DeleteBook(id)
	if err != nil {
		res.WriteHeader(http.StatusInternalServerError)
		fmt.Println("Failed to delete book: ", err)
		json.NewEncoder(res).Encode(map[string]string{
			"error": "Failed to delete book",
		})
	}

	res.WriteHeader(http.StatusOK)
	json.NewEncoder(res).Encode(map[string]interface{}{
		"message": "Book deleted successfully",
		"book": deletedBook,
	})
}