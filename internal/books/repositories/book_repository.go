package repositories

import (
	"errors"
	"libmvc/internal/books/models"
	"sync"
)

type BookRepository struct {
	mu     sync.Mutex
	books  map[int64]*models.Book
	nextID int64
}

// Create implements [models.BookRepository].
func (b *BookRepository) Create(book *models.Book) error {

	b.mu.Lock()
	defer b.mu.Unlock()
	book.ID = b.nextID
	b.nextID++
	b.books[book.ID] = book
	return nil

}

// DeleteBook implements [models.BookRepository].
func (b *BookRepository) DeleteBook(id int64) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	_, ok := b.books[id]
	if !ok {
		return errors.New("book not found")
	}

	delete(b.books, id)
	return nil
}

// GetAllBooks implements [models.BookRepository].
func (b *BookRepository) GetAllBooks() ([]*models.Book, error) {

	b.mu.Lock()
	defer b.mu.Unlock()
	books := make([]*models.Book, 0, len(b.books))
	for _, book := range b.books {
		books = append(books, book)
	}

	return books, nil

}

// GetBook implements [models.BookRepository].
func (b *BookRepository) GetBook(id int64) (*models.Book, error) {

	b.mu.Lock()
	defer b.mu.Unlock()

	book, ok := b.books[id]
	if !ok {
		return nil, errors.New("book not found")
	}
	return book, nil

}

// UpdateBook implements [models.BookRepository].
func (b *BookRepository) UpdateBook(id int64, book *models.Book) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	_, ok := b.books[id]
	if !ok {
		return errors.New("book not found")
	}
	book.ID = id
	b.books[id] = book
	return nil

}

func NewBookRepository() models.BookRepository {
	return &BookRepository{
		books:  make(map[int64]*models.Book),
		nextID: 1,
	}
}
