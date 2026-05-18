package models

import (
	"fmt"
	// "log"

	_ "github.com/go-sql-driver/mysql" // The underscore means we import it for its side-effects (registering the driver)
	"github.com/jmoiron/sqlx"
	// "github.com/rahul810050/go-book-store/pkg/config"
)


type Book struct {
	ID int `db:"id" json:"id"`
	Title string `db:"title" json:"title"`
	Author string `db:"author" json:"author"`
	Price float64 `db:"price" json:"price"`
}

type BookStoreDB struct {
	*sqlx.DB
}

const bookSchema = `
CREATE TABLE IF NOT EXISTS books (
	id INT AUTO_INCREMENT,
	title VARCHAR(255) NOT NULL,
	author VARCHAR(255) NOT NULL,
	price DECIMAL(10,2) NOT NULL,
	PRIMARY KEY (id)
)`

func CreateBookTable(db *sqlx.DB) error {
	_, err := db.Exec(bookSchema)
	if err != nil {
		return fmt.Errorf("error creating books table: %w", err)
	}
	fmt.Println("Books table ensured in database")
	return nil
}

func (db *BookStoreDB) CreateBook(b Book) error {
	query := `INSERT INTO books (title, author, price) VALUES (?, ?, ?)`

	_, err := db.Exec(query, b.Title, b.Author, b.Price)
	return err
}

func (db *BookStoreDB) GetAllBooks() ([]Book, error){
	var books []Book
	query := `SELECT * FROM books`
	err := db.Select(&books, query)
	return books, err
}

func (db *BookStoreDB) GetBookById(id int) (Book, error){
	var book Book
	query := `SELECT * FROM books WHERE id = ?`
	err := db.Get(&book, query, id)
	return book, err
}

func (db *BookStoreDB) UpdateBook(id int, updatedBook Book) (Book, error){
	query := `UPDATE books SET title = ?, author = ?, price = ? WHERE id = ?`

	_, err := db.Exec(query, updatedBook.Title, updatedBook.Author, updatedBook.Price, id)
	if err != nil {
		fmt.Println("Failed updating the book data", err)
		return Book{}, err
	}
	updatedBook.ID = id
	return updatedBook, nil
}

func (db *BookStoreDB) DeleteBook(id int) (Book, error){
	bookToDelete, err := db.GetBookById(id)
	if err != nil {
		return Book{}, fmt.Errorf("Could not find book to delete: %w", err)
	}
	query := `DELETE FROM books WHERE id = ?`
	_, err = db.Exec(query, id)
	if err != nil {
		fmt.Println("Failed to delete book", err)
		return Book{}, err
	}
	return bookToDelete, nil
}