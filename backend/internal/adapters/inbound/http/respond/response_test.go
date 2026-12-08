package respond

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"pms-backend/internal/domain"
)

func TestParsePageQueryDefaultsAndCustom(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/projects", nil)
	pq := ParsePageQuery(req)
	if pq.Page != 1 || pq.PerPage != 10 || pq.All {
		t.Fatalf("expected default page=1 per_page=10 all=false, got %+v", pq)
	}

	req2 := httptest.NewRequest("GET", "/api/projects?page=3&per_page=25", nil)
	pq2 := ParsePageQuery(req2)
	if pq2.Page != 3 || pq2.PerPage != 25 || pq2.All {
		t.Fatalf("expected page=3 per_page=25 all=false, got %+v", pq2)
	}

	req3 := httptest.NewRequest("GET", "/api/projects?per_page=500", nil)
	pq3 := ParsePageQuery(req3)
	if pq3.PerPage != 200 {
		t.Fatalf("expected per_page clamped to 200, got %d", pq3.PerPage)
	}

	req4 := httptest.NewRequest("GET", "/api/projects?all=1", nil)
	pq4 := ParsePageQuery(req4)
	if !pq4.All {
		t.Fatalf("expected all=true for all=1")
	}

	req5 := httptest.NewRequest("GET", "/api/projects?per_page=all", nil)
	pq5 := ParsePageQuery(req5)
	if !pq5.All {
		t.Fatalf("expected all=true for per_page=all")
	}
}

func TestWritePaginatedResponse(t *testing.T) {
	rec := httptest.NewRecorder()
	pq := domain.PageQuery{Page: 2, PerPage: 10}
	WritePaginated(rec, []string{"a", "b"}, pq, 23)

	var body APIResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode JSON: %v", err)
	}
	if body.Error || body.Pagination == nil {
		t.Fatalf("expected non-error response with pagination, got %+v", body)
	}
	if body.Pagination.Page != 2 || body.Pagination.PerPage != 10 || body.Pagination.Total != 23 || body.Pagination.TotalPages != 3 {
		t.Fatalf("unexpected pagination meta: %+v", body.Pagination)
	}
}
