package common

import (
	"context"
	"fmt"

	"pms-backend/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// NormalizePage validates and bounds page, perPage, and computes SQL offset.
func NormalizePage(pq domain.PageQuery) (page int, perPage int, offset int) {
	page = pq.Page
	if page <= 0 {
		page = 1
	}
	perPage = pq.PerPage
	if perPage <= 0 {
		perPage = 10
	}
	if perPage > 200 {
		perPage = 200
	}
	offset = (page - 1) * perPage
	return page, perPage, offset
}

// QueryPaginated counts total matching rows for baseQuery (without ORDER BY/LIMIT)
// and queries the requested page unless pq.All is true.
func QueryPaginated(
	ctx context.Context,
	pool *pgxpool.Pool,
	baseQuery string,
	orderBy string,
	args []interface{},
	pq domain.PageQuery,
) (pgx.Rows, int, error) {
	var total int
	countQuery := "SELECT COUNT(*) FROM (" + baseQuery + ") AS _cnt_sub"
	if err := pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	fullQuery := baseQuery
	if orderBy != "" {
		fullQuery += " " + orderBy
	}

	queryArgs := make([]interface{}, len(args))
	copy(queryArgs, args)
	if !pq.All {
		_, perPage, offset := NormalizePage(pq)
		fullQuery += fmt.Sprintf(" LIMIT $%d OFFSET $%d", len(queryArgs)+1, len(queryArgs)+2)
		queryArgs = append(queryArgs, perPage, offset)
	}

	rows, err := pool.Query(ctx, fullQuery, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}
