package repository

import (
	"context"
	"errors"
	"flash-sale/internal/model"

	"gorm.io/gorm"
)

var (
	ErrDuplicateOrder = errors.New("duplicate order")
)

type RepoOrder struct {
	db *gorm.DB
}

func NewRepoOrder(db *gorm.DB) *RepoOrder {
	return &RepoOrder{
		db: db,
	}
}

func (o *RepoOrder) WithTx(tx *gorm.DB) *RepoOrder {
	return &RepoOrder{db: tx}
}

func (o *RepoOrder) Create(ctx context.Context, order *model.Order) error {
	return o.db.WithContext(ctx).Create(order).Error
}
