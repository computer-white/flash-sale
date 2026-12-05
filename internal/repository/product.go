package repository

import (
	"context"
	"errors"
	"flash-sale/internal/model"

	"gorm.io/gorm"
)

var (
	ErrNotFound    = errors.New("not found product by product_id") // no corresponding product was found through product ID
	ErrNotFoundAll = errors.New("not found products")              // no products available
	ErrSoldOut     = errors.New("insufficient stock")              // insufficient stock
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

func (p *RepoProduct) ListProducts(ctx context.Context) ([]model.Product, error) {
	var pro []model.Product
	res := p.db.WithContext(ctx).Find(&pro)
	if err := res.Error; err != nil {
		return nil, err
	}

	if res.RowsAffected == 0 {
		return []model.Product{}, ErrNotFoundAll
	}
	return pro, nil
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
