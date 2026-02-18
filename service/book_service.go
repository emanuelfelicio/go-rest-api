package service

import (
	"github.com/emanuelfelicio/go-rest-api/entity"
	"github.com/emanuelfelicio/go-rest-api/repository"
)

type bookService struct {
	repository repository.BookRepository
}

func NewBookService(repo repository.BookRepository) BookService {
	return &bookService{repository: repo}
}

func (s *bookService) FindAll() ([]entity.Book, error) {
	return s.repository.FindAll()
}

func (s *bookService) FindByID(id int64) (entity.Book, error) {
	return s.repository.FindByID(id)
}

func (s *bookService) Create(book entity.Book) (entity.Book, error) {
	return s.repository.Create(book)
}

func (s *bookService) Update(id int64, book entity.Book) (entity.Book, error) {
	return s.repository.Update(id, book)
}

func (s *bookService) Delete(id int64) error {
	return s.repository.Delete(id)
}
