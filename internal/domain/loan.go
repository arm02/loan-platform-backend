package domain

import (
	"context"
)

type Loan struct {
	ID     uint    `gorm:"primaryKey" json:"id"`
	UserID uint    `json:"user_id"`
	Amount float64 `json:"amount"`
	Status string  `json:"status"`
}

type LoanRepository interface {
	GetById(ctx context.Context, loanId uint) (*Loan, error)
	Save(ctx context.Context, loan *Loan) error
	GetAll(ctx context.Context, page int, limit int) ([]Loan, int64, error)
}

type LoanService interface {
	CreateLoan(ctx context.Context, userID uint, amount float64) (*Loan, error)
	GetLoanByID(ctx context.Context, loanID uint) (*Loan, error)
	GetLoans(ctx context.Context, page int, limit int) ([]Loan, int64, error)
}
