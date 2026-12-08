package chat

import (
	"context"
	"strings"

	"pms-backend/internal/domain/chat"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ChatRepo struct {
	pool *pgxpool.Pool
}

func NewChatRepo(pool *pgxpool.Pool) *ChatRepo {
	return &ChatRepo{pool: pool}
}

func makeShortName(first, last string) string {
	s := ""
	if len(first) > 0 {
		s += strings.ToUpper(string([]rune(first)[0]))
	}
	if len(last) > 0 {
		s += strings.ToUpper(string([]rune(last)[0]))
	}
	return s
}

func (r *ChatRepo) ListChatUsers(ctx context.Context, currentUserID int, allowedGroups []int) ([]chat.ChatUser, error) {
	if len(allowedGroups) == 0 {
		allowedGroups = []int{1}
	}
	rows, err := r.pool.Query(ctx, `
		SELECT u.id, u.email, COALESCE(u.first_name,''), COALESCE(u.last_name,''),
		       COALESCE(u.profile,''), COALESCE(g.id, 2),
		       COALESCE(NULLIF(TRIM(g.description),''), g.name, 'Team Member'),
		       (SELECT COUNT(*) FROM messages m WHERE m.type = 'chat' AND m.from_id = u.id AND m.to_id = $1 AND m.is_read = 0)
		FROM users u
		JOIN users_groups ug ON ug.user_id = u.id
		JOIN groups g ON g.id = ug.group_id
		WHERE u.id != $1 AND u.active = 1 AND g.id = ANY($2)
		ORDER BY u.first_name ASC, u.last_name ASC
	`, currentUserID, allowedGroups)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []chat.ChatUser{}
	for rows.Next() {
		var u chat.ChatUser
		if rows.Scan(&u.ID, &u.Email, &u.FirstName, &u.LastName, &u.Profile, &u.GroupID, &u.Role, &u.UnreadCount) == nil {
			u.FullName = strings.TrimSpace(u.FirstName + " " + u.LastName)
			if u.FullName == "" {
				u.FullName = u.Email
			}
			u.ShortName = makeShortName(u.FirstName, u.LastName)
			list = append(list, u)
		}
	}
	return list, nil
}

func (r *ChatRepo) ListMessages(ctx context.Context, currentUserID, oppositeUserID int) ([]chat.ChatMessage, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, from_id, to_id, message, is_read, created
		FROM messages
		WHERE type = 'chat' AND ((from_id = $1 AND to_id = $2) OR (from_id = $2 AND to_id = $1))
		ORDER BY id ASC
	`, currentUserID, oppositeUserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []chat.ChatMessage{}
	for rows.Next() {
		var m chat.ChatMessage
		if rows.Scan(&m.ID, &m.FromID, &m.ToID, &m.Message, &m.IsRead, &m.Created) == nil {
			m.Text = m.Message
			if m.FromID == currentUserID {
				m.Position = "right"
			} else {
				m.Position = "left"
			}
			list = append(list, m)
		}
	}
	return list, nil
}

func (r *ChatRepo) CreateMessage(ctx context.Context, fromID, toID int, message string) (int, error) {
	var id int
	err := r.pool.QueryRow(ctx, `
		INSERT INTO messages (type, from_id, to_id, message, is_read)
		VALUES ('chat', $1, $2, $3, 0) RETURNING id
	`, fromID, toID, message).Scan(&id)
	return id, err
}

func (r *ChatRepo) MarkRead(ctx context.Context, fromID, toID int) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE messages SET is_read = 1
		WHERE type = 'chat' AND from_id = $1 AND to_id = $2 AND is_read = 0
	`, fromID, toID)
	return err
}

func (r *ChatRepo) DeleteConversation(ctx context.Context, userA, userB int) error {
	_, err := r.pool.Exec(ctx, `
		DELETE FROM messages
		WHERE type = 'chat' AND ((from_id = $1 AND to_id = $2) OR (from_id = $2 AND to_id = $1))
	`, userA, userB)
	return err
}

func (r *ChatRepo) CountUnreadMessages(ctx context.Context, userID int) (int, error) {
	var count int
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM messages WHERE type = 'chat' AND to_id = $1 AND is_read = 0
	`, userID).Scan(&count)
	return count, err
}
