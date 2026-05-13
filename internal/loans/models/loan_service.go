package models

type LoanService interface {
	Create(bookId, userId int64) (*Loan, error)
	ReturnLoan(loanId int64) error
	GetLoan(loanId int64) (*Loan, error)
	GetLoansByUserId(userId int64) ([]*Loan, error)
	GetAllLoans() ([]*Loan, error)
}
