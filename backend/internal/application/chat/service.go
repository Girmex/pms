package chat

import (
	"context"
	"strings"
	"time"

	"pms-backend/internal/domain"
	"pms-backend/internal/domain/auth"
	"pms-backend/internal/domain/chat"
	"pms-backend/internal/ports"
)

type ChatService struct {
	repo     ports.ChatRepository
	settings ports.SettingsRepository
	realtime ports.RealtimeHub
}

func NewChatService(repo ports.ChatRepository, settings ports.SettingsRepository, rt ...ports.RealtimeHub) *ChatService {
	var hub ports.RealtimeHub
	if len(rt) > 0 {
		hub = rt[0]
	}
	return &ChatService{repo: repo, settings: settings, realtime: hub}
}

func (s *ChatService) GetChatUsers(ctx context.Context, user *auth.AuthUser) ([]chat.ChatUser, error) {
	roles, err := s.settings.ListRoles(ctx)
	if err != nil {
		return s.repo.ListChatUsers(ctx, user.ID, []int{1, 2})
	}
	clientPerms := s.settings.GetPermissionsForGroup(ctx, 3)

	allowedGroups := []int{}
	if user.IsAdmin() {
		for _, r := range roles {
			if r.IsAdmin || r.ID == 1 || r.Permissions["chat_view"] == 1 {
				allowedGroups = append(allowedGroups, r.ID)
			}
		}
	} else if user.IsClient() {
		if clientPerms["team_members_and_client_can_chat"] == 1 {
			for _, r := range roles {
				if r.ID == 3 {
					continue
				}
				if r.IsAdmin || r.ID == 1 || r.Permissions["chat_view"] == 1 {
					allowedGroups = append(allowedGroups, r.ID)
				}
			}
		} else {
			for _, r := range roles {
				if r.IsAdmin || r.ID == 1 {
					allowedGroups = append(allowedGroups, r.ID)
				}
			}
		}
	} else {
		userPerms := s.settings.GetPermissionsForGroup(ctx, user.GroupID)
		for _, r := range roles {
			if r.ID == 3 {
				if userPerms["team_members_and_client_can_chat"] == 1 && clientPerms["chat_view"] == 1 {
					allowedGroups = append(allowedGroups, 3)
				}
				continue
			}
			if r.IsAdmin || r.ID == 1 || r.Permissions["chat_view"] == 1 || r.ID == user.GroupID {
				allowedGroups = append(allowedGroups, r.ID)
			}
		}
	}
	if len(allowedGroups) == 0 {
		allowedGroups = []int{1}
	}
	return s.repo.ListChatUsers(ctx, user.ID, allowedGroups)
}

func (s *ChatService) GetMessages(ctx context.Context, user *auth.AuthUser, oppositeUserID int) ([]chat.ChatMessage, error) {
	if oppositeUserID <= 0 {
		return nil, domain.NewError(domain.ErrBadRequest, "Valid opposite_user_id is required")
	}
	return s.repo.ListMessages(ctx, user.ID, oppositeUserID)
}

func (s *ChatService) SendMessage(ctx context.Context, user *auth.AuthUser, toID int, message string) (int, error) {
	message = strings.TrimSpace(message)
	if toID <= 0 || message == "" {
		return 0, domain.NewError(domain.ErrBadRequest, "Recipient and message are required")
	}
	id, err := s.repo.CreateMessage(ctx, user.ID, toID, message)
	if err != nil {
		return 0, err
	}
	if s.realtime != nil {
		payload := map[string]interface{}{
			"id":      id,
			"from_id": user.ID,
			"to_id":   toID,
			"message": message,
			"created": time.Now().UTC().Format(time.RFC3339),
		}
		s.realtime.PublishToUsers([]int{toID, user.ID}, "chat:message", payload)
		s.realtime.PublishToUser(toID, "notification:new", map[string]interface{}{"type": "chat", "from_id": user.ID})
	}
	return id, nil
}

func (s *ChatService) MarkRead(ctx context.Context, user *auth.AuthUser, oppositeUserID int) error {
	if oppositeUserID <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Valid opposite_user_id is required")
	}
	if err := s.repo.MarkRead(ctx, oppositeUserID, user.ID); err != nil {
		return err
	}
	if s.realtime != nil {
		s.realtime.PublishToUsers([]int{user.ID, oppositeUserID}, "chat:read", map[string]interface{}{
			"reader_id": user.ID,
			"peer_id":   oppositeUserID,
		})
	}
	return nil
}

func (s *ChatService) DeleteChat(ctx context.Context, user *auth.AuthUser, oppositeUserID int) error {
	if !user.IsAdmin() && !s.settings.HasPermission(ctx, user.GroupID, "chat_delete") {
		return domain.NewError(domain.ErrForbidden, "Access Denied")
	}
	if oppositeUserID <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Valid opposite_user_id is required")
	}
	if err := s.repo.DeleteConversation(ctx, user.ID, oppositeUserID); err != nil {
		return err
	}
	if s.realtime != nil {
		s.realtime.PublishToUsers([]int{user.ID, oppositeUserID}, "chat:deleted", map[string]interface{}{
			"actor_id": user.ID,
			"peer_id":  oppositeUserID,
		})
	}
	return nil
}