package products_taxes

import (
	"context"
	"fmt"
	"strings"

	"pms-backend/internal/adapters/outbound/postgres/common"
	"pms-backend/internal/domain"
	"pms-backend/internal/domain/products_taxes"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ProductTaxRepo struct {
	pool *pgxpool.Pool
}

func NewProductTaxRepo(pool *pgxpool.Pool) *ProductTaxRepo {
	return &ProductTaxRepo{pool: pool}
}

func (r *ProductTaxRepo) ListProducts(ctx context.Context, search string) ([]products_taxes.Product, error) {
	list, _, err := r.ListProductsPaged(ctx, search, "", domain.PageQuery{All: true})
	return list, err
}

func (r *ProductTaxRepo) ListProductsPaged(ctx context.Context, search, category string, pq domain.PageQuery) ([]products_taxes.Product, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}
	idx := 1
	if search != "" {
		where = append(where, fmt.Sprintf("(name ILIKE $%d OR category ILIKE $%d OR unit ILIKE $%d)", idx, idx, idx))
		args = append(args, "%"+search+"%")
		idx++
	}
	if category != "" {
		where = append(where, fmt.Sprintf("LOWER(category) = LOWER($%d)", idx))
		args = append(args, category)
		idx++
	}
	baseQuery := fmt.Sprintf(`
		SELECT id, name, unit, category, unit_cost, price, created
		FROM products WHERE %s
	`, strings.Join(where, " AND "))

	rows, total, err := common.QueryPaginated(ctx, r.pool, baseQuery, "ORDER BY id ASC", args, pq)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := []products_taxes.Product{}
	for rows.Next() {
		var p products_taxes.Product
		if rows.Scan(&p.ID, &p.Name, &p.Unit, &p.Category, &p.UnitCost, &p.Price, &p.Created) == nil {
			list = append(list, p)
		}
	}
	return list, total, nil
}

func (r *ProductTaxRepo) CreateProduct(ctx context.Context, name, unit, category string, unitCost, price float64) (int, error) {
	var id int
	err := r.pool.QueryRow(ctx, `
		INSERT INTO products (name, unit, category, unit_cost, price)
		VALUES ($1, $2, $3, $4, $5) RETURNING id
	`, name, unit, category, unitCost, price).Scan(&id)
	return id, err
}

func (r *ProductTaxRepo) UpdateProduct(ctx context.Context, id int, name, unit, category string, unitCost, price float64) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE products SET name = $1, unit = $2, category = $3, unit_cost = $4, price = $5 WHERE id = $6
	`, name, unit, category, unitCost, price, id)
	return err
}

func (r *ProductTaxRepo) DeleteProduct(ctx context.Context, id int) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM products WHERE id = $1`, id)
	return err
}

func (r *ProductTaxRepo) ListTaxes(ctx context.Context) ([]products_taxes.Tax, error) {
	list, _, err := r.ListTaxesPaged(ctx, "", domain.PageQuery{All: true})
	return list, err
}

func (r *ProductTaxRepo) ListTaxesPaged(ctx context.Context, search string, pq domain.PageQuery) ([]products_taxes.Tax, int, error) {
	where := "1=1"
	args := []interface{}{}
	if search != "" {
		where = "title ILIKE $1"
		args = append(args, "%"+search+"%")
	}
	baseQuery := fmt.Sprintf(`SELECT id, title, tax, created FROM taxes WHERE %s`, where)
	rows, total, err := common.QueryPaginated(ctx, r.pool, baseQuery, "ORDER BY id ASC", args, pq)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := []products_taxes.Tax{}
	for rows.Next() {
		var t products_taxes.Tax
		if rows.Scan(&t.ID, &t.Title, &t.Tax, &t.Created) == nil {
			list = append(list, t)
		}
	}
	return list, total, nil
}

func (r *ProductTaxRepo) CreateTax(ctx context.Context, title string, rate float64) (int, error) {
	var id int
	err := r.pool.QueryRow(ctx, `INSERT INTO taxes (title, tax) VALUES ($1, $2) RETURNING id`, title, rate).Scan(&id)
	return id, err
}

func (r *ProductTaxRepo) UpdateTax(ctx context.Context, id int, title string, rate float64) error {
	_, err := r.pool.Exec(ctx, `UPDATE taxes SET title = $1, tax = $2 WHERE id = $3`, title, rate, id)
	return err
}

func (r *ProductTaxRepo) DeleteTax(ctx context.Context, id int) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM taxes WHERE id = $1`, id)
	return err
}

func (r *ProductTaxRepo) SumProductPrices(ctx context.Context, productIDs []int) (float64, error) {
	if len(productIDs) == 0 {
		return 0, nil
	}
	var total float64
	err := r.pool.QueryRow(ctx, `SELECT COALESCE(SUM(price), 0) FROM products WHERE id = ANY($1)`, productIDs).Scan(&total)
	return total, err
}

func (r *ProductTaxRepo) ListProductsByIDs(ctx context.Context, ids []int) ([]products_taxes.Product, error) {
	if len(ids) == 0 {
		return []products_taxes.Product{}, nil
	}
	rows, err := r.pool.Query(ctx, `
		SELECT id, name, unit, category, unit_cost, price, created
		FROM products WHERE id = ANY($1) ORDER BY id ASC
	`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []products_taxes.Product{}
	for rows.Next() {
		var p products_taxes.Product
		if rows.Scan(&p.ID, &p.Name, &p.Unit, &p.Category, &p.UnitCost, &p.Price, &p.Created) == nil {
			list = append(list, p)
		}
	}
	return list, nil
}

func (r *ProductTaxRepo) GetTaxMap(ctx context.Context) (map[int]products_taxes.Tax, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, title, tax, created FROM taxes`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	m := map[int]products_taxes.Tax{}
	for rows.Next() {
		var t products_taxes.Tax
		if rows.Scan(&t.ID, &t.Title, &t.Tax, &t.Created) == nil {
			m[t.ID] = t
		}
	}
	return m, nil
}