package dto

import (
	"time"

	"pms-backend/internal/domain"
)

type CreateProductRequest struct {
	Name     string  `json:"name" validate:"required"`
	Unit     string  `json:"unit"`
	Category string  `json:"category"`
	UnitCost float64 `json:"unit_cost" validate:"gte=0"`
	Price    float64 `json:"price" validate:"gte=0"`
}

type EditProductRequest struct {
	UpdateID int     `json:"update_id"`
	ID       int     `json:"id"`
	Name     string  `json:"name" validate:"required"`
	Unit     string  `json:"unit"`
	Category string  `json:"category"`
	UnitCost float64 `json:"unit_cost" validate:"gte=0"`
	Price    float64 `json:"price" validate:"gte=0"`
}

func (r EditProductRequest) ResolveID() int {
	if r.UpdateID > 0 {
		return r.UpdateID
	}
	return r.ID
}

type ProductResponse struct {
	ID       int       `json:"id"`
	Name     string    `json:"name"`
	Unit     string    `json:"unit"`
	Category string    `json:"category"`
	UnitCost float64   `json:"unit_cost"`
	Price    float64   `json:"price"`
	Created  time.Time `json:"created"`
}

func FromProducts(src []domain.Product) []ProductResponse {
	out := make([]ProductResponse, len(src))
	for i, p := range src {
		out[i] = ProductResponse{
			ID: p.ID, Name: p.Name, Unit: p.Unit, Category: p.Category,
			UnitCost: p.UnitCost, Price: p.Price, Created: p.Created,
		}
	}
	return out
}

type SaveTaxRequest struct {
	UpdateID int     `json:"update_id"`
	ID       int     `json:"id"`
	Title    string  `json:"title" validate:"required"`
	Tax      float64 `json:"tax" validate:"gte=0,lte=100"`
	Rate     float64 `json:"rate" validate:"gte=0,lte=100"`
}

func (r SaveTaxRequest) ResolveID() int {
	if r.UpdateID > 0 {
		return r.UpdateID
	}
	return r.ID
}

func (r SaveTaxRequest) ResolveRate() float64 {
	if r.Tax != 0 {
		return r.Tax
	}
	return r.Rate
}

type TaxResponse struct {
	ID      int       `json:"id"`
	Title   string    `json:"title"`
	Tax     float64   `json:"tax"`
	Created time.Time `json:"created"`
}

func FromTaxes(src []domain.Tax) []TaxResponse {
	out := make([]TaxResponse, len(src))
	for i, t := range src {
		out[i] = TaxResponse{ID: t.ID, Title: t.Title, Tax: t.Tax, Created: t.Created}
	}
	return out
}
