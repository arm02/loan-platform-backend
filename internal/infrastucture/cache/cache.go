package cache

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"arm02.github.io/loan-platform-backend/internal/domain"
	"github.com/redis/go-redis/v9"
)

type LoadCache struct {
	Client *redis.Client
}

func NewLoadCache(rdb *redis.Client) *LoadCache {
	return &LoadCache{Client: rdb}
}

func (c *LoadCache) SetLoan(ctx context.Context, loan *domain.Loan) error {
	key := "loan:" + strconv.Itoa(int(loan.ID))
	data, err := json.Marshal(loan)
	if err != nil {
		return err
	}
	return c.Client.Set(ctx, key, data, 10*time.Minute).Err()
}

func (c *LoadCache) GetLoan(ctx context.Context, id uint) (*domain.Loan, error) {
	key := "loan:" + strconv.Itoa(int(id))
	data, err := c.Client.Get(ctx, key).Result()
	if err == redis.Nil {
		return nil, nil
	} else if err != nil {
		return nil, err
	}

	var loan domain.Loan
	if err := json.Unmarshal([]byte(data), &loan); err != nil {
		return nil, err
	}

	return &loan, nil
}
