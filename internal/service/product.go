package service

import (
	"context"
	"flash-sale/internal/model"
	"flash-sale/internal/repository"
)

type ProductService struct {
	repo *repository.RepoProduct
}

func NewProductService(r *repository.RepoProduct) *ProductService {
	return &ProductService{
		repo: r,
	}
}

func (p *ProductService) ListProductById(ctx context.Context, id int64) (*model.Product, error) {
	return p.repo.ListProduct(ctx, id)
}
