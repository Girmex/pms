package respond

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type sampleValidatedReq struct {
	Title    string  `json:"title" validate:"required,min=2"`
	Email    string  `json:"email" validate:"required,email"`
	Budget   float64 `json:"budget" validate:"gte=0"`
	Password string  `json:"password" validate:"required,min=8"`
	Confirm  string  `json:"confirm_password" validate:"required,eqfield=Password"`
}

func TestDecodeAndValidateSuccess(t *testing.T) {
	body := `{"title":"Villa","email":"client@example.com","budget":5000,"password":"secret123","confirm_password":"secret123"}`
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	rec := httptest.NewRecorder()
	var dst sampleValidatedReq

	if !DecodeAndValidate(rec, req, &dst) {
		t.Fatalf("expected valid payload to pass, got HTTP %d: %s", rec.Code, rec.Body.String())
	}
	if dst.Title != "Villa" || dst.Email != "client@example.com" {
		t.Fatalf("unexpected decoded struct: %+v", dst)
	}
}

func TestDecodeAndValidateFieldErrors(t *testing.T) {
	body := `{"title":"","email":"bad-email","budget":-10,"password":"123","confirm_password":"456"}`
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	rec := httptest.NewRecorder()
	var dst sampleValidatedReq

	if DecodeAndValidate(rec, req, &dst) {
		t.Fatalf("expected invalid payload to fail validation")
	}
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected HTTP 400, got %d", rec.Code)
	}

	var resp APIResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid error JSON: %v", err)
	}
	if !resp.Error || len(resp.Errors) < 5 {
		t.Fatalf("expected structured field errors for all 5 fields, got %+v", resp)
	}
	for _, key := range []string{"title", "email", "budget", "password", "confirm_password"} {
		if _, ok := resp.Errors[key]; !ok {
			t.Fatalf("missing validation error key %q in %+v", key, resp.Errors)
		}
	}
}
