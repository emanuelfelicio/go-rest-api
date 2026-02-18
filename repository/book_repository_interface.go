package repository

import "github.com/emanuelfelicio/go-rest-api/entity"

type BookRepository interface {
	FindAll() ([]entity.Book, error)
	FindByID(id int64) (entity.Book, error)
	Create(book entity.Book) (entity.Book, error)
	Update(id int64, book entity.Book) (entity.Book, error)
	Delete(id int64) error
}
