package chat

import (
	"net/http"
	"strconv"

	"pms-backend/internal/adapters/inbound/http/dto"
	appmw "pms-backend/internal/adapters/inbound/http/middleware"
	"pms-backend/internal/adapters/inbound/http/respond"
	"pms-backend/internal/ports"
)

type ChatHandler struct {
	svc ports.ChatService
}

func NewChatHandler(svc ports.ChatService) *ChatHandler {
	return &ChatHandler{svc: svc}
}

// GetChatUsers godoc
// @Summary      List chat peers with unread counts
// @Tags         Chat
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  respond.APIResponse
// @Router       /chat/users [get]
func (h *ChatHandler) GetChatUsers(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	list, err := h.svc.GetChatUsers(r.Context(), u)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "OK", dto.FromChatUsers(list))
}

// GetChatMessages godoc
// @Summary      Get direct chat thread messages
// @Tags         Chat
// @Security     BearerAuth
// @Produce      json
// @Param        opposite_user_id  query     int  true  "Peer user ID"
// @Success      200               {object}  respond.APIResponse
// @Router       /chat/messages [get]
func (h *ChatHandler) GetChatMessages(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	q := r.URL.Query()
	oppID, _ := strconv.Atoi(q.Get("opposite_user_id"))
	if oppID == 0 {
		oppID, _ = strconv.Atoi(q.Get("user_id"))
	}
	list, err := h.svc.GetMessages(r.Context(), u, oppID)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "OK", dto.FromChatMessages(list))
}

// SendChatMessage godoc
// @Summary      Send direct chat message
// @Tags         Chat
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.SendChatMessageRequest  true  "Chat message"
// @Success      200   {object}  respond.APIResponse
// @Failure      400   {object}  respond.APIResponse
// @Router       /chat/messages [post]
func (h *ChatHandler) SendChatMessage(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	var req dto.SendChatMessageRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	id, err := h.svc.SendMessage(r.Context(), u, req.ResolveToID(), req.Message)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Message sent", dto.IDResponse{ID: id})
}

// MarkChatRead godoc
// @Summary      Mark conversation as read
// @Tags         Chat
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.ChatPeerRequest  true  "Peer user ID"
// @Success      200   {object}  respond.APIResponse
// @Router       /chat/mark-read [post]
func (h *ChatHandler) MarkChatRead(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	var req dto.ChatPeerRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	if err := h.svc.MarkRead(r.Context(), u, req.ResolveOppositeUserID()); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Marked read", nil)
}

// DeleteChat godoc
// @Summary      Delete conversation history with peer
// @Tags         Chat
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.ChatPeerRequest  true  "Peer user ID"
// @Success      200   {object}  respond.APIResponse
// @Router       /chat/delete [post]
func (h *ChatHandler) DeleteChat(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	var req dto.ChatPeerRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	if err := h.svc.DeleteChat(r.Context(), u, req.ResolveOppositeUserID()); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Conversation cleared", nil)
}
