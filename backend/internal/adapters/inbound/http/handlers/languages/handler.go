package languages

import (
	"net/http"
	"strconv"

	"pms-backend/internal/adapters/inbound/http/dto"
	"pms-backend/internal/adapters/inbound/http/respond"
	"pms-backend/internal/ports"

	"github.com/go-chi/chi/v5"
)

type LanguageHandler struct {
	svc ports.LanguageService
}

func NewLanguageHandler(svc ports.LanguageService) *LanguageHandler {
	return &LanguageHandler{svc: svc}
}

// GetLanguages godoc
// @Summary      List languages (paginated)
// @Tags         Languages
// @Produce      json
// @Param        active    query     string  false  "1 for active only"
// @Param        search    query     string  false  "Search"
// @Param        page      query     int     false  "Page"
// @Param        per_page  query     int     false  "Per page"
// @Success      200       {object}  respond.APIResponse
// @Router       /languages [get]
func (h *LanguageHandler) GetLanguages(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	onlyActive := q.Get("active") == "1"
	pq := respond.ParsePageQuery(r)
	list, total, err := h.svc.GetLanguagesPaged(r.Context(), onlyActive, q.Get("search"), pq)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WritePaginated(w, dto.FromLanguages(list), pq, total)
}

// CreateLanguage godoc
// @Summary      Create language (Admin)
// @Tags         Languages
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.CreateLanguageRequest  true  "Language payload"
// @Success      200   {object}  respond.APIResponse
// @Failure      400   {object}  respond.APIResponse
// @Router       /languages [post]
func (h *LanguageHandler) CreateLanguage(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateLanguageRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	id, err := h.svc.CreateLanguage(r.Context(), req.Language, req.ShortCode, req.Active)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Language created", dto.IDResponse{ID: id})
}

// EditLanguage godoc
// @Summary      Update language and translations (Admin)
// @Tags         Languages
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.EditLanguageRequest  true  "Language payload"
// @Success      200   {object}  respond.APIResponse
// @Failure      400   {object}  respond.APIResponse
// @Router       /languages [put]
func (h *LanguageHandler) EditLanguage(w http.ResponseWriter, r *http.Request) {
	var req dto.EditLanguageRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	if err := h.svc.EditLanguage(r.Context(), req.ToDomain()); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Language updated", nil)
}

// DeleteLanguage godoc
// @Summary      Delete language (Admin)
// @Tags         Languages
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Language ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /languages/{id} [delete]
func (h *LanguageHandler) DeleteLanguage(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.DeleteLanguage(r.Context(), id); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Language deleted", nil)
}
