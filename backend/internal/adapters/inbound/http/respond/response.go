package respond

import (
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strconv"
	"strings"

	"pms-backend/internal/domain"

	"go.uber.org/zap"
)

type PaginationMeta struct {
	Page       int `json:"page"`
	PerPage    int `json:"per_page"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

type APIResponse struct {
	Error      bool              `json:"error"`
	Message    string            `json:"message"`
	Errors     map[string]string `json:"errors,omitempty"`
	Data       interface{}       `json:"data,omitempty"`
	Pagination *PaginationMeta   `json:"pagination,omitempty"`
	Summary    interface{}       `json:"summary,omitempty"`
}

func ParsePageQuery(r *http.Request) domain.PageQuery {
	q := r.URL.Query()
	allFlag := q.Get("all")
	perPageRaw := strings.TrimSpace(q.Get("per_page"))
	all := allFlag == "1" || strings.EqualFold(allFlag, "true") || strings.EqualFold(perPageRaw, "all")

	page, _ := strconv.Atoi(q.Get("page"))
	if page <= 0 {
		page = 1
	}
	perPage, _ := strconv.Atoi(perPageRaw)
	if perPage <= 0 {
		perPage, _ = strconv.Atoi(q.Get("limit"))
	}
	if perPage <= 0 {
		perPage = 10
	}
	if perPage > 200 {
		perPage = 200
	}
	return domain.PageQuery{
		Page:    page,
		PerPage: perPage,
		All:     all,
	}
}

func BuildPaginationMeta(pq domain.PageQuery, total int) *PaginationMeta {
	if pq.All {
		perPage := total
		if perPage <= 0 {
			perPage = 10
		}
		return &PaginationMeta{
			Page:       1,
			PerPage:    perPage,
			Total:      total,
			TotalPages: 1,
		}
	}
	page := pq.Page
	if page <= 0 {
		page = 1
	}
	perPage := pq.PerPage
	if perPage <= 0 {
		perPage = 10
	}
	totalPages := (total + perPage - 1) / perPage
	if totalPages < 1 {
		totalPages = 1
	}
	return &PaginationMeta{
		Page:       page,
		PerPage:    perPage,
		Total:      total,
		TotalPages: totalPages,
	}
}

func WriteJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func WriteSuccess(w http.ResponseWriter, message string, data interface{}) {
	WriteJSON(w, http.StatusOK, APIResponse{
		Error:   false,
		Message: message,
		Data:    data,
	})
}

func WritePaginated(w http.ResponseWriter, data interface{}, pq domain.PageQuery, total int) {
	WriteJSON(w, http.StatusOK, APIResponse{
		Error:      false,
		Message:    "OK",
		Data:       data,
		Pagination: BuildPaginationMeta(pq, total),
	})
}

func WritePaginatedWithSummary(w http.ResponseWriter, data interface{}, pq domain.PageQuery, total int, summary interface{}) {
	WriteJSON(w, http.StatusOK, APIResponse{
		Error:      false,
		Message:    "OK",
		Data:       data,
		Pagination: BuildPaginationMeta(pq, total),
		Summary:    summary,
	})
}

func WriteError(w http.ResponseWriter, status int, message string) {
	WriteJSON(w, status, APIResponse{
		Error:   true,
		Message: message,
	})
}

func WriteDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrBadRequest):
		WriteError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, domain.ErrUnauthorized):
		WriteError(w, http.StatusUnauthorized, err.Error())
	case errors.Is(err, domain.ErrForbidden):
		WriteError(w, http.StatusForbidden, err.Error())
	case errors.Is(err, domain.ErrNotFound):
		WriteError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, domain.ErrConflict):
		WriteError(w, http.StatusConflict, err.Error())
	case errors.Is(err, domain.ErrTooManyRequests):
		WriteError(w, http.StatusTooManyRequests, err.Error())
	case errors.Is(err, domain.ErrExternalGateway):
		WriteError(w, http.StatusBadGateway, err.Error())
	default:
		zap.L().Error("unhandled server error", zap.Error(err))
		WriteError(w, http.StatusInternalServerError, err.Error())
	}
}

func DecodeJSON(r *http.Request, dst interface{}) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(dst)
}

func ClientIP(r *http.Request) string {
	if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
		return strings.TrimSpace(strings.Split(fwd, ",")[0])
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}
