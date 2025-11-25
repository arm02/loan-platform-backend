package db

import (
	"context"
	"errors"

	"arm02.github.io/loan-platform-backend/internal/domain"
	"gorm.io/gorm"
)

type LoanRepository struct {
	DB *gorm.DB
}

func NewLoanRepository(db *gorm.DB) *LoanRepository {
	return &LoanRepository{DB: db}
}

func (r *LoanRepository) GetById(ctx context.Context, id uint) (*domain.Loan, error) {
	var loan domain.Loan

	if err := r.DB.WithContext(ctx).First(&loan, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("not found")
		}
		return nil, err
	}
	return &loan, nil
}

func (r *LoanRepository) Save(ctx context.Context, loan *domain.Loan) error {
	return r.DB.WithContext(ctx).Save(loan).Error
}

func (r *LoanRepository) GetAll(ctx context.Context, page int, limit int) ([]domain.Loan, int64, error) {
	var loans []domain.Loan
	var total int64

	if err := r.DB.WithContext(ctx).Model(&domain.Loan{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit

	if err := r.DB.WithContext(ctx).Limit(limit).Offset(offset).Find(&loans).Error; err != nil {
		return nil, 0, err
	}

	return loans, total, nil
}
