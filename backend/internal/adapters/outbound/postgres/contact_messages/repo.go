package contact_messages

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"pms-backend/internal/adapters/outbound/postgres/common"
	"pms-backend/internal/domain"
	"pms-backend/internal/domain/contact_messages"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ContactMessageRepo struct {
	pool *pgxpool.Pool
}

func NewContactMessageRepo(pool *pgxpool.Pool) *ContactMessageRepo {
	return &ContactMessageRepo{pool: pool}
}

func (r *ContactMessageRepo) CreateContactMessage(ctx context.Context, input contact_messages.SubmitContactMessageInput) (int, error) {
	scopes := input.Scopes
	if scopes == nil {
		scopes = []string{}
	}
	scopesJSON, _ := json.Marshal(scopes)
	var id int
	err := r.pool.QueryRow(ctx, `
		INSERT INTO contact_messages (name, email, phone, service, scopes, location, budget, message, status)
		VALUES ($1, $2, $3, $4, $5::jsonb, $6, $7, $8, 'unread')
		RETURNING id
	`, input.Name, input.Email, input.Phone, input.Service, string(scopesJSON), input.Location, input.Budget, input.Message).Scan(&id)
	return id, err
}

func (r *ContactMessageRepo) ListContactMessages(ctx context.Context, statusFilter, search string) ([]contact_messages.ContactMessage, error) {
	list, _, _, err := r.ListContactMessagesPaged(ctx, statusFilter, search, "", "", "", domain.PageQuery{All: true})
	return list, err
}

func (r *ContactMessageRepo) ListContactMessagesPaged(ctx context.Context, statusFilter, search, fromDate, toDate, converted string, pq domain.PageQuery) ([]contact_messages.ContactMessage, int, map[string]int, error) {
	where := []string{"1=1"}
	args := []interface{}{}
	idx := 1

	if s := strings.TrimSpace(statusFilter); s != "" {
		where = append(where, fmt.Sprintf("status = $%d", idx))
		args = append(args, s)
		idx++
	}
	if fromDate != "" {
		where = append(where, fmt.Sprintf("DATE(created) >= $%d", idx))
		args = append(args, fromDate)
		idx++
	}
	if toDate != "" {
		where = append(where, fmt.Sprintf("DATE(created) <= $%d", idx))
		args = append(args, toDate)
		idx++
	}
	if converted == "1" {
		where = append(where, "lead_id IS NOT NULL")
	} else if converted == "0" {
		where = append(where, "lead_id IS NULL")
	}
	if q := strings.TrimSpace(search); q != "" {
		where = append(where, fmt.Sprintf("(name ILIKE $%d OR email ILIKE $%d OR phone ILIKE $%d OR service ILIKE $%d OR location ILIKE $%d OR message ILIKE $%d)", idx, idx, idx, idx, idx, idx))
		args = append(args, "%"+q+"%")
		idx++
	}

	baseQuery := fmt.Sprintf(`
		SELECT id, name, email, phone, service, scopes, location, budget, message, status, admin_note, lead_id, created
		FROM contact_messages
		WHERE %s
	`, strings.Join(where, " AND "))

	rows, total, err := common.QueryPaginated(ctx, r.pool, baseQuery, "ORDER BY id DESC", args, pq)
	if err != nil {
		return nil, 0, nil, err
	}
	defer rows.Close()

	list := []contact_messages.ContactMessage{}
	for rows.Next() {
		var m contact_messages.ContactMessage
		var scopesRaw []byte
		if rows.Scan(&m.ID, &m.Name, &m.Email, &m.Phone, &m.Service, &scopesRaw, &m.Location, &m.Budget, &m.Message, &m.Status, &m.AdminNote, &m.LeadID, &m.Created) == nil {
			m.Scopes = []string{}
			if len(scopesRaw) > 0 {
				_ = json.Unmarshal(scopesRaw, &m.Scopes)
			}
			list = append(list, m)
		}
	}

	summary := map[string]int{
		"total": 0, "unread": 0, "read": 0, "replied": 0, "archived": 0, "converted": 0,
	}
	var sumTotal, sumUnread, sumRead, sumReplied, sumArchived, sumConverted int
	if r.pool.QueryRow(ctx, `
		SELECT COUNT(*),
		       COUNT(*) FILTER (WHERE status = 'unread'),
		       COUNT(*) FILTER (WHERE status = 'read'),
		       COUNT(*) FILTER (WHERE status = 'replied'),
		       COUNT(*) FILTER (WHERE status = 'archived'),
		       COUNT(*) FILTER (WHERE lead_id IS NOT NULL)
		FROM contact_messages
	`).Scan(&sumTotal, &sumUnread, &sumRead, &sumReplied, &sumArchived, &sumConverted) == nil {
		summary["total"] = sumTotal
		summary["unread"] = sumUnread
		summary["read"] = sumRead
		summary["replied"] = sumReplied
		summary["archived"] = sumArchived
		summary["converted"] = sumConverted
	}

	return list, total, summary, nil
}

func (r *ContactMessageRepo) GetContactMessageByID(ctx context.Context, id int) (*contact_messages.ContactMessage, error) {
	var m contact_messages.ContactMessage
	var scopesRaw []byte
	err := r.pool.QueryRow(ctx, `
		SELECT id, name, email, phone, service, scopes, location, budget, message, status, admin_note, lead_id, created
		FROM contact_messages WHERE id = $1
	`, id).Scan(&m.ID, &m.Name, &m.Email, &m.Phone, &m.Service, &scopesRaw, &m.Location, &m.Budget, &m.Message, &m.Status, &m.AdminNote, &m.LeadID, &m.Created)
	if err != nil {
		return nil, domain.ErrNotFound
	}
	m.Scopes = []string{}
	if len(scopesRaw) > 0 {
		_ = json.Unmarshal(scopesRaw, &m.Scopes)
	}
	return &m, nil
}

func (r *ContactMessageRepo) UpdateContactMessage(ctx context.Context, id int, status, adminNote string) error {
	res, err := r.pool.Exec(ctx, `
		UPDATE contact_messages SET status = $1, admin_note = $2 WHERE id = $3
	`, status, adminNote, id)
	if err != nil {
		return err
	}
	if res.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *ContactMessageRepo) LinkLeadToContactMessage(ctx context.Context, id, leadID int) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE contact_messages SET lead_id = $1, status = CASE WHEN status = 'unread' THEN 'read' ELSE status END
		WHERE id = $2
	`, leadID, id)
	return err
}

func (r *ContactMessageRepo) DeleteContactMessage(ctx context.Context, id int) error {
	_, _ = r.pool.Exec(ctx, `DELETE FROM notifications WHERE type = 'new_contact' AND type_id = $1`, id)
	_, err := r.pool.Exec(ctx, `DELETE FROM contact_messages WHERE id = $1`, id)
	return err
}
