package services

import (
	"errors"
	bm "libmvc/internal/books/models"
	"libmvc/internal/loans/models"
	um "libmvc/internal/users/models"
	"time"
)

type LoansService struct {
	repository  models.LoanRepository
	bookService bm.BookService
	userService um.UserService
}

func NewLoansService(repo models.LoanRepository, userService um.UserService, bookService bm.BookService) models.LoanService {
	return &LoansService{
		repository:  repo,
		bookService: bookService,
		userService: userService,
	}
}

// Create implements [models.LoanService].
func (l *LoansService) Create(bookId int64, userId int64) (*models.Loan, error) {
	//Validate
	book, err := l.bookService.GetBook(bookId)
	if err != nil {
		return nil, err
	}

	if book.Quantity < 1 {
		return nil, errors.New("book is not avaliable")
	}

	user, err := l.userService.GetUser(userId)
	if err != nil {
		return nil, err
	}

	activeLoans, err := l.repository.GetActiveLoansByUserId(user.ID)

	if err != nil {
		return nil, err
	}

	if len(activeLoans) == 5 {
		return nil, errors.New("max loans reached")
	}

	loan := &models.Loan{
		BookId:     bookId,
		UserId:     userId,
		BorrowedAt: time.Now(),
		Status:     models.ACTIVE,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	err = l.repository.Create(loan)
	if err != nil {
		return nil, err
	}

	book.Quantity--
	if err = l.bookService.UpdateBook(bookId, book); err != nil {
		return nil, err
	}

	return loan, err
}

// GetAllLoans implements [models.LoanService].
func (l *LoansService) GetAllLoans() ([]*models.Loan, error) {
	return l.repository.GetAllLoans()
}

// GetLoan implements [models.LoanService].
func (l *LoansService) GetLoan(loanId int64) (*models.Loan, error) {
	return l.repository.GetLoan(loanId)
}

// GetLoansByUserId implements [models.LoanService].
func (l *LoansService) GetLoansByUserId(userId int64) ([]*models.Loan, error) {
	return l.repository.GetActiveLoansByUserId(userId)
}

// ReturnLoan implements [models.LoanService].
func (l *LoansService) ReturnLoan(loanId int64) error {
	loan, err := l.repository.GetLoan(loanId)
	if err != nil {
		return err
	}

	if loan == nil {
		return errors.New("loan not found")
	}

	if loan.Status == models.RETURNED {
		return errors.New("book already returned")
	}

	book, err := l.bookService.GetBook(loan.BookId)
	if err != nil {
		return err
	}
	book.Quantity++
	if err := l.bookService.UpdateBook(book.ID, book); err != nil {
		return err
	}

	loan.Status = models.RETURNED
	loan.UpdatedAt = time.Now()
	loan.ReturnedAt = time.Now()

	if err := l.repository.UpdateLoan(loan); err != nil {
		return err
	}

	return nil
}
