package repositories

import (
	"libmvc/internal/loans/models"
	"sync"
)

type LoanRepository struct {
	mu     sync.Mutex
	loans  map[int64]*models.Loan
	nextID int64
}

func (l *LoanRepository) Create(loan *models.Loan) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	loan.ID = l.nextID
	l.nextID++
	l.loans[loan.ID] = loan
	return nil
}

func (l *LoanRepository) GetActiveLoansByUserId(userId int64) ([]*models.Loan, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	activeLoans := []*models.Loan{}
	for _, loan := range l.loans {
		if loan.UserId == userId && loan.Status == models.ACTIVE {
			activeLoans = append(activeLoans, loan)
		}
	}
	return activeLoans, nil
}

func (l *LoanRepository) GetAllLoans() ([]*models.Loan, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	loans := make([]*models.Loan,0, len(l.loans))

	for _, loan := range l.loans {
		loans = append(loans, loan)
	}
	return loans, nil

}

func (l *LoanRepository) GetLoan(loanId int64) (*models.Loan, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	loan, ok := l.loans[loanId]
	if !ok {
		return nil, nil
	}

	return loan, nil
}

func (l *LoanRepository) ReturnLoan(loanId int64) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	loan, ok := l.loans[loanId]
	if !ok {
		return nil
	}
	loan.Status = models.RETURNED
	return nil
}

func (l *LoanRepository) UpdateLoan(loan *models.Loan) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	_, ok := l.loans[loan.ID]
	if !ok {
		return nil
	}
	l.loans[loan.ID] = loan
	return nil
}

func NewLoanRepository() models.LoanRepository {
	return &LoanRepository{
		loans:  make(map[int64]*models.Loan),
		mu:     sync.Mutex{},
		nextID: 0,
	}
}
