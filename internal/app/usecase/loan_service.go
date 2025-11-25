package usecase

import (
	"context"
	"fmt"
	"log"

	"arm02.github.io/loan-platform-backend/internal/domain"
	"arm02.github.io/loan-platform-backend/internal/pkg/workerpool"
)

type LoanService struct {
	repo      domain.LoanRepository
	wokerPool workerpool.WorkerPool
}

func NewLoanService(repo domain.LoanRepository, wokerPool workerpool.WorkerPool) *LoanService {
	return &LoanService{repo: repo, wokerPool: wokerPool}
}

func (s *LoanService) CreateLoan(ctx context.Context, userID uint, amount float64) (*domain.Loan, error) {
	if amount <= 0 {
		return nil, domain.ErrInvalidAmount
	}

	loan := &domain.Loan{
		UserID: userID,
		Amount: amount,
		Status: "PENDING",
	}

	if err := s.repo.Save(ctx, loan); err != nil {
		return nil, fmt.Errorf("failed to save loan to repository: %w", err)
	}

	s.wokerPool.JobQueue <- func() {
		log.Println("Sending notification for loan:", loan.ID)
	}

	return loan, nil
}

func (s *LoanService) GetLoanByID(ctx context.Context, loanID uint) (*domain.Loan, error) {
	loan, err := s.repo.GetById(ctx, loanID)
	if err != nil {
		return nil, fmt.Errorf("failed to get loan data: %w", err)
	}

	return loan, nil
}

func (s *LoanService) GetLoans(ctx context.Context, page int, limit int) ([]domain.Loan, int64, error) {
	loans, total, err := s.repo.GetAll(ctx, page, limit)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get loan data: %w", err)
	}

	return loans, total, nil
}
