package repository

import (
	"database/sql"

	"github.com/emanuelfelicio/go-rest-api/customerrors"
	"github.com/emanuelfelicio/go-rest-api/entity"
)

type bookRepository struct {
	db *sql.DB
}

func NewBookRepository(db *sql.DB) BookRepository {
	return &bookRepository{db: db}
}

func (r *bookRepository) FindAll() ([]entity.Book, error) {
	rows, err := r.db.Query("SELECT id, title, author, description FROM books")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var books []entity.Book
	for rows.Next() {
		var book entity.Book
		if err := rows.Scan(&book.ID, &book.Title, &book.Author, &book.Description); err != nil {
			return nil, err
		}
		books = append(books, book)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return books, nil
}

func (r *bookRepository) FindByID(id int64) (entity.Book, error) {
	var book entity.Book
	err := r.db.QueryRow("SELECT id, title, author, description FROM books WHERE id = $1", id).Scan(&book.ID, &book.Title, &book.Author, &book.Description)
	if err != nil {
		if err == sql.ErrNoRows {
			return entity.Book{}, customerrors.ErrNotFound
		}
		return entity.Book{}, err
	}
	return book, nil
}

func (r *bookRepository) Create(book entity.Book) (entity.Book, error) {
	err := r.db.QueryRow("INSERT INTO books (title,author,description) VALUES($1, $2, $3) RETURNING id", book.Title, book.Author, book.Description).Scan(&book.ID)
	if err != nil {
		return entity.Book{}, err
	}
	return book, nil
}

func (r *bookRepository) Update(id int64, book entity.Book) (entity.Book, error) {
	updatedBook := entity.Book{}
	row := r.db.QueryRow(`UPDATE books SET title=$1,author=$2,description=$3 WHERE id=$4 RETURNING id,title,author,description`, book.Title, book.Author, book.Description, id)
	err := row.Scan(&updatedBook.ID, &updatedBook.Title, &updatedBook.Author, &updatedBook.Description)
	if err != nil {
		if err == sql.ErrNoRows {
			return entity.Book{}, customerrors.ErrNotFound
		}
		return entity.Book{}, err
	}
	return updatedBook, nil
}

func (r *bookRepository) Delete(id int64) error {
	res, err := r.db.Exec(`DELETE FROM books WHERE id=$1`, id)
	if err != nil {
		return err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return customerrors.ErrNotFound
	}
	return nil
}
