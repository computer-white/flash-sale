package repository

import (
	"context"
	"errors"
	"flash-sale/internal/model"

	"gorm.io/gorm"
)

var (
	ErrDuplicateOrder = errors.New("duplicate order")
	ErrNotFoundOrders = errors.New("not found orders by user_id")
	ErrNotFoundOrder  = errors.New("not found order by id")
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

// ListByUser list order by user_id
func (o *RepoOrder) ListByUser(ctx context.Context, userID int64) ([]model.Order, error) {
	var orders []model.Order
	res := o.db.WithContext(ctx).Where("user_id = ?", userID).Order("id desc").Find(&orders)
	if err := res.Error; err != nil {
		return nil, err
	}
	if res.RowsAffected == 0 {
		return nil, ErrNotFoundOrders
	}
	return orders, nil
}

// GetById list order by order_id
func (o *RepoOrder) GetById(ctx context.Context, id int64) (*model.Order, error) {
	var order model.Order
	res := o.db.WithContext(ctx).Where("id = ?", id).First(&order)
	if err := res.Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFoundOrder
		}
		return nil, err
	}
	return &order, nil
}

// CancelOrder cancel the order in the transaction
func (o *RepoOrder) CancelOrder(ctx context.Context, id int64) (int64, error) {
	res := o.db.WithContext(ctx).
		Model(&model.Order{}).
		Where("id = ? AND status = ?", id, model.OrderStatusPending).
		Update("status", model.OrderStatusCanceled)
	return res.RowsAffected, res.Error
}
