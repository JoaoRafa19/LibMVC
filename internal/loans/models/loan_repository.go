package models

type LoanRepository interface {
	Create(loan *Loan) error
	ReturnLoan(loanId int64) error
	GetLoan(loanId int64) (*Loan, error)
	GetActiveLoansByUserId(userId int64) ([]*Loan, error)
	GetAllLoans() ([]*Loan, error)
	UpdateLoan(loan *Loan) error
}
