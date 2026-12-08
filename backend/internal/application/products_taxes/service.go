package products_taxes

import (
	"context"
	"strings"

	"pms-backend/internal/domain"
	"pms-backend/internal/domain/products_taxes"
	"pms-backend/internal/ports"
)

type ProductTaxService struct {
	repo ports.ProductTaxRepository
}

func NewProductTaxService(repo ports.ProductTaxRepository) *ProductTaxService {
	return &ProductTaxService{repo: repo}
}

func (s *ProductTaxService) GetProducts(ctx context.Context, search string) ([]products_taxes.Product, error) {
	return s.repo.ListProducts(ctx, search)
}

func (s *ProductTaxService) GetProductsPaged(ctx context.Context, search, category string, pq domain.PageQuery) ([]products_taxes.Product, int, error) {
	return s.repo.ListProductsPaged(ctx, search, category, pq)
}

func (s *ProductTaxService) CreateProduct(ctx context.Context, name, unit, category string, unitCost, price float64) (int, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return 0, domain.NewError(domain.ErrBadRequest, "Product name and price are required")
	}
	unit = strings.TrimSpace(unit)
	if unit == "" {
		unit = "pcs"
	}
	category = strings.TrimSpace(category)
	if category == "" {
		category = "Material"
	}
	if price == 0 && unitCost > 0 {
		price = unitCost
	}
	return s.repo.CreateProduct(ctx, name, unit, category, unitCost, price)
}

func (s *ProductTaxService) EditProduct(ctx context.Context, id int, name, unit, category string, unitCost, price float64) error {
	name = strings.TrimSpace(name)
	if id <= 0 || name == "" {
		return domain.NewError(domain.ErrBadRequest, "Valid update_id and name are required")
	}
	unit = strings.TrimSpace(unit)
	if unit == "" {
		unit = "pcs"
	}
	category = strings.TrimSpace(category)
	if category == "" {
		category = "Material"
	}
	return s.repo.UpdateProduct(ctx, id, name, unit, category, unitCost, price)
}

func (s *ProductTaxService) DeleteProduct(ctx context.Context, id int) error {
	if id <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Invalid product ID")
	}
	return s.repo.DeleteProduct(ctx, id)
}

func (s *ProductTaxService) GetTaxes(ctx context.Context) ([]products_taxes.Tax, error) {
	return s.repo.ListTaxes(ctx)
}

func (s *ProductTaxService) GetTaxesPaged(ctx context.Context, search string, pq domain.PageQuery) ([]products_taxes.Tax, int, error) {
	return s.repo.ListTaxesPaged(ctx, search, pq)
}

func (s *ProductTaxService) SaveTax(ctx context.Context, updateID int, title string, rate float64) (int, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return 0, domain.NewError(domain.ErrBadRequest, "Tax title and percentage are required")
	}
	if updateID > 0 {
		return updateID, s.repo.UpdateTax(ctx, updateID, title, rate)
	}
	return s.repo.CreateTax(ctx, title, rate)
}

func (s *ProductTaxService) DeleteTax(ctx context.Context, id int) error {
	if id <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Invalid tax ID")
	}
	return s.repo.DeleteTax(ctx, id)
}