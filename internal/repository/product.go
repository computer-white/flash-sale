package repository

import (
	"context"
	"errors"
	"flash-sale/internal/model"

	"gorm.io/gorm"
)

var (
	ErrNotFound = errors.New("not found product")  // 没有找到商品ID对应的商品
	ErrSoldOut  = errors.New("insufficient stock") // 库存不足
)

type RepoProduct struct {
	db *gorm.DB
}

func NewRepoProduct(db *gorm.DB) *RepoProduct {
	return &RepoProduct{
		db: db,
	}
}

func (p *RepoProduct) WithTx(tx *gorm.DB) *RepoProduct {
	return &RepoProduct{
		db: tx,
	}
}

func (p *RepoProduct) ListProduct(ctx context.Context, id int64) (*model.Product, error) {
	var pro model.Product
	res := p.db.WithContext(ctx).Where("id = ?", id).First(&pro)
	if err := res.Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &pro, nil
}

func (p *RepoProduct) DescStock(ctx context.Context, id int64) (int64, error) {
	res := p.db.WithContext(ctx).
		Model(&model.Product{}).
		Where("id = ? AND stock > 0", id).
		UpdateColumn("stock", gorm.Expr("stock - 1"))
	return res.RowsAffected, res.Error
}

func (p *RepoProduct) IncrStock(ctx context.Context, id int64) (int64, error) {
	res := p.db.WithContext(ctx).
		Model(&model.Product{}).
		Where("id = ?", id).
		UpdateColumn("stock", gorm.Expr("stock + 1"))
	return res.RowsAffected, res.Error
}
