package languages

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"pms-backend/internal/adapters/outbound/postgres/common"
	"pms-backend/internal/domain"
	"pms-backend/internal/domain/languages"

	"github.com/jackc/pgx/v5/pgxpool"
)

type LanguageRepo struct {
	pool *pgxpool.Pool
}

func NewLanguageRepo(pool *pgxpool.Pool) *LanguageRepo {
	return &LanguageRepo{pool: pool}
}

func (r *LanguageRepo) ListLanguages(ctx context.Context, onlyActive bool) ([]languages.Language, error) {
	list, _, err := r.ListLanguagesPaged(ctx, onlyActive, "", domain.PageQuery{All: true})
	return list, err
}

func (r *LanguageRepo) ListLanguagesPaged(ctx context.Context, onlyActive bool, search string, pq domain.PageQuery) ([]languages.Language, int, error) {
	where := []string{"LOWER(TRIM(language)) IN ('english', 'amharic')"}
	args := []interface{}{}
	idx := 1
	if onlyActive {
		where = append(where, "status = 1")
	}
	if search != "" {
		where = append(where, fmt.Sprintf("(language ILIKE $%d OR short_code ILIKE $%d)", idx, idx))
		args = append(args, "%"+search+"%")
		idx++
	}
	baseQuery := fmt.Sprintf(`SELECT id, language, short_code, active, status, translations, created FROM languages WHERE %s`, strings.Join(where, " AND "))

	rows, total, err := common.QueryPaginated(ctx, r.pool, baseQuery, "ORDER BY id ASC", args, pq)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := []languages.Language{}
	for rows.Next() {
		var l languages.Language
		var raw []byte
		if rows.Scan(&l.ID, &l.Language, &l.ShortCode, &l.Active, &l.Status, &raw, &l.Created) == nil {
			l.Translations = map[string]string{}
			if len(raw) > 0 {
				_ = json.Unmarshal(raw, &l.Translations)
			}
			l.RTL = l.Active == 1
			list = append(list, l)
		}
	}
	return list, total, nil
}

func (r *LanguageRepo) CreateLanguage(ctx context.Context, language, shortCode string, active int) (int, error) {
	var id int
	err := r.pool.QueryRow(ctx, `
		INSERT INTO languages (language, short_code, active, status, translations)
		VALUES ($1, $2, $3, 1, '{}'::jsonb) RETURNING id
	`, language, shortCode, active).Scan(&id)
	return id, err
}

func (r *LanguageRepo) UpdateLanguage(ctx context.Context, lang languages.Language) error {
	raw, _ := json.Marshal(lang.Translations)
	if len(raw) == 0 {
		raw = []byte("{}")
	}
	_, err := r.pool.Exec(ctx, `
		UPDATE languages SET language = $1, short_code = $2, active = $3, status = $4, translations = $5::jsonb
		WHERE id = $6
	`, lang.Language, lang.ShortCode, lang.Active, lang.Status, string(raw), lang.ID)
	return err
}

func (r *LanguageRepo) DeleteLanguage(ctx context.Context, id int) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM languages WHERE id = $1`, id)
	return err
}
