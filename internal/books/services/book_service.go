package services

import (
	"errors"
	"libmvc/internal/books/models"
)

type BookService struct {
	bookRepository models.BookRepository
}

// Create implements [models.BookService].
func (b *BookService) Create(book *models.Book) error {
	if book.Title == "" {
		return errors.New("invalid book title")
	}
	if book.Author == "" {
		return errors.New("invalid book Author")
	}
	if book.Quantity <= 0 {
		return errors.New("invalid book quantity")
	}

	return b.bookRepository.Create(book)

}

// DeleteBook implements [models.BookService].
func (b *BookService) DeleteBook(id int64) error {
	return b.bookRepository.DeleteBook(id)
}

// GetAllBooks implements [models.BookService].
func (b *BookService) GetAllBooks() ([]*models.Book, error) {
	return b.bookRepository.GetAllBooks()
}

// GetBook implements [models.BookService].
func (b *BookService) GetBook(id int64) (*models.Book, error) {
	return b.bookRepository.GetBook(id)
}

// UpdateBook implements [models.BookService].
func (b *BookService) UpdateBook(id int64, book *models.Book) error {
	return b.bookRepository.UpdateBook(id, book)
}

func NewBookService(repo models.BookRepository) models.BookService {
	return & BookService{
		bookRepository: repo,
	}
}
