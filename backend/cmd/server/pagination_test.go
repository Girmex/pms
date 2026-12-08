package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	httpadapter "pms-backend/internal/adapters/inbound/http"
	"pms-backend/internal/config"
	"pms-backend/internal/container"

	"github.com/gorilla/websocket"
	"github.com/xuri/excelize/v2"
)

func TestLivePaginatedAndFilteredEndpoints(t *testing.T) {
	if os.Getenv("PMS_LIVE_TEST") != "1" {
		t.Skip("set PMS_LIVE_TEST=1 to run live Postgres pagination integration tests")
	}
	_ = os.Chdir("../..")
	cfg := config.Load()
	ctr, err := container.NewContainer(cfg)
	if err != nil {
		t.Fatalf("container init failed: %v", err)
	}
	defer ctr.Close()

	token, err := ctr.Tokens.Sign(1, time.Hour)
	if err != nil {
		t.Fatalf("token sign failed: %v", err)
	}

	router := httpadapter.NewRouter(cfg, ctr.Handlers, ctr.Tokens, ctr.UserRepo, ctr.SettingsRepo)

	endpoints := []string{
		"/api/projects",
		"/api/tasks",
		"/api/invoices",
		"/api/invoices/payments",
		"/api/estimates",
		"/api/products",
		"/api/taxes",
		"/api/expenses",
		"/api/users/team",
		"/api/users/clients",
		"/api/users/all",
		"/api/leads",
		"/api/contact-messages",
		"/api/attendance",
		"/api/leaves",
		"/api/timesheet",
		"/api/meetings",
		"/api/todo",
		"/api/notes",
		"/api/notifications",
		"/api/broadcast",
		"/api/reports/income?from=2020-01-01&to=2030-12-31",
		"/api/reports/income-vs-expenses?from=2020-01-01&to=2030-12-31",
		"/api/permission-audit-logs",
		"/api/languages",
	}

	type pageResp struct {
		Error      bool            `json:"error"`
		Message    string          `json:"message"`
		Data       json.RawMessage `json:"data"`
		Pagination *struct {
			Page       int `json:"page"`
			PerPage    int `json:"per_page"`
			Total      int `json:"total"`
			TotalPages int `json:"total_pages"`
		} `json:"pagination"`
		Summary map[string]int `json:"summary"`
	}

	doGet := func(url string) pageResp {
		req := httptest.NewRequest("GET", url, nil)
		req.AddCookie(&http.Cookie{Name: "auth_token", Value: token})
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s returned HTTP %d: %s", url, rec.Code, rec.Body.String())
		}
		var out pageResp
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("GET %s invalid JSON: %v", url, err)
		}
		if out.Error || out.Pagination == nil {
			t.Fatalf("GET %s expected pagination metadata, got %+v", url, out)
		}
		return out
	}

	for _, ep := range endpoints {
		// 1. Default per_page=10
		r1 := doGet(ep)
		if r1.Pagination.PerPage != 10 || r1.Pagination.Page != 1 {
			t.Fatalf("GET %s expected default page=1 per_page=10, got %+v", ep, r1.Pagination)
		}
		// 2. Custom per_page=5
		sep := "?"
		if len(ep) > 0 {
			for i := 0; i < len(ep); i++ {
				if ep[i] == '?' {
					sep = "&"
					break
				}
			}
		}
		r2 := doGet(ep + sep + "page=1&per_page=5&search=zzz_no_match_xyz")
		if r2.Pagination.PerPage != 5 {
			t.Fatalf("GET %s custom per_page=5 failed, got %+v", ep, r2.Pagination)
		}
		// 3. Bypass all=1
		r3 := doGet(ep + sep + "all=1")
		if r3.Pagination.TotalPages != 1 {
			t.Fatalf("GET %s all=1 expected total_pages=1, got %+v", ep, r3.Pagination)
		}
	}

	cm := doGet("/api/contact-messages")
	if cm.Summary == nil {
		t.Fatalf("expected summary KPI map on /api/contact-messages")
	}

	// Verify combined search + filter + custom pagination returns matching results cleanly
	teamRes := doGet("/api/users/team?active=1&page=1&per_page=2&search=a")
	if teamRes.Pagination.PerPage != 2 || teamRes.Pagination.Page != 1 {
		t.Fatalf("expected combined filter+search+pagination on /api/users/team, got %+v", teamRes.Pagination)
	}
	projRes := doGet("/api/projects?status=1&sort=name&page=1&per_page=5&search=a")
	if projRes.Pagination.PerPage != 5 || projRes.Pagination.Page != 1 {
		t.Fatalf("expected combined filter+search+pagination on /api/projects, got %+v", projRes.Pagination)
	}
	cashRes := doGet("/api/reports/income-vs-expenses?from=2020-01-01&to=2030-12-31&activity=nonzero&search=202&page=1&per_page=5")
	if cashRes.Pagination.PerPage != 5 || cashRes.Pagination.Page != 1 {
		t.Fatalf("expected combined filter+search+pagination on /api/reports/income-vs-expenses, got %+v", cashRes.Pagination)
	}

	t.Run("ExcelExports", func(t *testing.T) {
		exportCases := []struct {
			path     string
			enHeader string
			amHeader string
		}{
			{"/api/projects/export?search=a", "Title", "ርዕስ"},
			{"/api/tasks/export?search=a", "Title", "ርዕስ"},
			{"/api/invoices/export", "Invoice ID", "የደረሰኝ መለያ"},
			{"/api/invoices/payments/export", "Method", "ዘዴ"},
			{"/api/estimates/export", "Estimate ID", "የግምት መለያ"},
			{"/api/products/export", "Name", "ስም"},
			{"/api/expenses/export", "Description", "መግለጫ"},
			{"/api/users/team/export?active=1", "Name", "ስም"},
			{"/api/users/clients/export", "Company", "ኩባንያ"},
			{"/api/leads/export", "Company", "ኩባንያ"},
			{"/api/contact-messages/export", "Message", "መልእክት"},
			{"/api/attendance/export", "Check In", "መግቢያ"},
			{"/api/leaves/export", "Days", "ቀናት"},
			{"/api/timesheet/export", "Total Time", "ጠቅላላ ጊዜ"},
			{"/api/meetings/export", "Title", "ርዕስ"},
			{"/api/todo/export", "Title", "ርዕስ"},
			{"/api/broadcast/export", "Subject", "ርዕስ"},
			{"/api/reports/income-vs-expenses/export?from=2025-01-01&to=2026-12-31", "Metric", "መለኪያ"},
		}

		checkXLSX := func(url, wantHeader string) {
			req := httptest.NewRequest("GET", url, nil)
			req.AddCookie(&http.Cookie{Name: "auth_token", Value: token})
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("GET %s returned HTTP %d: %s", url, rec.Code, rec.Body.String())
			}
			ct := rec.Header().Get("Content-Type")
			if !strings.Contains(ct, "spreadsheetml.sheet") {
				t.Fatalf("GET %s unexpected Content-Type: %s", url, ct)
			}
			cd := rec.Header().Get("Content-Disposition")
			if !strings.Contains(cd, ".xlsx") {
				t.Fatalf("GET %s expected .xlsx Content-Disposition, got: %s", url, cd)
			}
			f, err := excelize.OpenReader(bytes.NewReader(rec.Body.Bytes()))
			if err != nil {
				t.Fatalf("GET %s invalid xlsx binary: %v", url, err)
			}
			defer f.Close()
			sheets := f.GetSheetList()
			if len(sheets) == 0 {
				t.Fatalf("GET %s workbook has no sheets", url)
			}
			rows, err := f.GetRows(sheets[0])
			if err != nil || len(rows) == 0 {
				t.Fatalf("GET %s failed reading sheet %q header row: %v", url, sheets[0], err)
			}
			found := false
			for _, h := range rows[0] {
				if h == wantHeader {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("GET %s header row %v missing %q", url, rows[0], wantHeader)
			}
		}

		for _, tc := range exportCases {
			checkXLSX(tc.path, tc.enHeader)
			sep := "?"
			if strings.Contains(tc.path, "?") {
				sep = "&"
			}
			checkXLSX(tc.path+sep+"lang=amharic", tc.amHeader)
		}
	})

	t.Run("SwaggerAndValidation", func(t *testing.T) {
		// 1. Swagger UI & OpenAPI JSON enabled in development
		recDoc := httptest.NewRecorder()
		router.ServeHTTP(recDoc, httptest.NewRequest(http.MethodGet, "/swagger/doc.json", nil))
		if recDoc.Code != http.StatusOK || !strings.Contains(recDoc.Body.String(), "PMS Construction & Project Management API") {
			t.Fatalf("expected Swagger doc.json 200, got %d: %s", recDoc.Code, recDoc.Body.String())
		}
		recUI := httptest.NewRecorder()
		router.ServeHTTP(recUI, httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil))
		if recUI.Code != http.StatusOK {
			t.Fatalf("expected Swagger UI 200, got %d", recUI.Code)
		}

		// 2. Swagger disabled when SwaggerEnabled is false (production default)
		prodCfg := *cfg
		prodCfg.SwaggerEnabled = false
		prodRouter := httpadapter.NewRouter(&prodCfg, ctr.Handlers, ctr.Tokens, ctr.UserRepo, ctr.SettingsRepo, ctr.Logger)
		recProd := httptest.NewRecorder()
		prodRouter.ServeHTTP(recProd, httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil))
		if recProd.Code != http.StatusNotFound {
			t.Fatalf("expected 404 when Swagger disabled, got %d", recProd.Code)
		}

		// 3. Field validation rejects invalid project creation payload with 400 + errors map
		badProj := httptest.NewRequest(http.MethodPost, "/api/projects", strings.NewReader(`{"title":"","budget":-100}`))
		badProj.AddCookie(&http.Cookie{Name: "auth_token", Value: token})
		recProj := httptest.NewRecorder()
		router.ServeHTTP(recProj, badProj)
		if recProj.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for invalid project, got %d: %s", recProj.Code, recProj.Body.String())
		}
		var errResp struct {
			Error  bool              `json:"error"`
			Errors map[string]string `json:"errors"`
		}
		if err := json.Unmarshal(recProj.Body.Bytes(), &errResp); err != nil {
			t.Fatalf("invalid validation response JSON: %v", err)
		}
		if !errResp.Error || errResp.Errors["title"] == "" || errResp.Errors["budget"] == "" {
			t.Fatalf("expected title & budget validation errors, got %+v", errResp)
		}

		// 4. Field validation rejects invalid public contact email
		badContact := httptest.NewRequest(http.MethodPost, "/api/public/contact", strings.NewReader(`{"name":"","email":"not-an-email"}`))
		recContact := httptest.NewRecorder()
		router.ServeHTTP(recContact, badContact)
		if recContact.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for invalid contact, got %d: %s", recContact.Code, recContact.Body.String())
		}
	})

	t.Run("DetailEndpointsAndNonNullSlices", func(t *testing.T) {
		// Verify projects list actually returns rows matching pagination total (catches scan failures)
		projListReq := httptest.NewRequest(http.MethodGet, "/api/projects?sort=latest&page=1&per_page=10", nil)
		projListReq.AddCookie(&http.Cookie{Name: "auth_token", Value: token})
		projListRec := httptest.NewRecorder()
		router.ServeHTTP(projListRec, projListReq)
		if projListRec.Code != http.StatusOK {
			t.Fatalf("GET /api/projects failed: %d", projListRec.Code)
		}
		var listParsed struct {
			Data       []struct{ ID int `json:"id"` } `json:"data"`
			Pagination struct{ Total int `json:"total"` } `json:"pagination"`
		}
		if err := json.Unmarshal(projListRec.Body.Bytes(), &listParsed); err != nil {
			t.Fatalf("unmarshal /api/projects failed: %v", err)
		}
		if listParsed.Pagination.Total > 0 && len(listParsed.Data) == 0 {
			t.Fatalf("GET /api/projects returned total=%d but data=[] (likely SQL scan mismatch)", listParsed.Pagination.Total)
		}
		if len(listParsed.Data) > 0 {
			pid := listParsed.Data[0].ID
			for _, u := range []string{
				"/api/projects/" + strings.TrimSpace(jsonNumber(pid)),
				"/api/projects/" + strings.TrimSpace(jsonNumber(pid)) + "/costing",
			} {
				req := httptest.NewRequest(http.MethodGet, u, nil)
				req.AddCookie(&http.Cookie{Name: "auth_token", Value: token})
				rec := httptest.NewRecorder()
				router.ServeHTTP(rec, req)
				if rec.Code != http.StatusOK {
					t.Fatalf("GET %s returned %d: %s", u, rec.Code, rec.Body.String())
				}
			}
		}

		// Verify invoice & estimate detail endpoints never return null arrays for taxes/products/line_items
		checkNonNullDetail := func(listURL, detailPrefix string) {
			lReq := httptest.NewRequest(http.MethodGet, listURL, nil)
			lReq.AddCookie(&http.Cookie{Name: "auth_token", Value: token})
			lRec := httptest.NewRecorder()
			router.ServeHTTP(lRec, lReq)
			var lp struct {
				Data []struct{ ID int `json:"id"` } `json:"data"`
			}
			_ = json.Unmarshal(lRec.Body.Bytes(), &lp)
			if len(lp.Data) == 0 {
				return
			}
			dReq := httptest.NewRequest(http.MethodGet, detailPrefix+jsonNumber(lp.Data[0].ID), nil)
			dReq.AddCookie(&http.Cookie{Name: "auth_token", Value: token})
			dRec := httptest.NewRecorder()
			router.ServeHTTP(dRec, dReq)
			if dRec.Code != http.StatusOK {
				t.Fatalf("GET %s%d returned %d: %s", detailPrefix, lp.Data[0].ID, dRec.Code, dRec.Body.String())
			}
			body := dRec.Body.String()
			for _, forbidden := range []string{`"taxes":null`, `"products":null`, `"line_items":null`, `"items":null`} {
				if strings.Contains(body, forbidden) {
					t.Fatalf("GET %s%d returned %s", detailPrefix, lp.Data[0].ID, forbidden)
				}
			}
		}
		checkNonNullDetail("/api/invoices?per_page=1", "/api/invoices/")
		checkNonNullDetail("/api/estimates?per_page=1", "/api/estimates/")
	})

	t.Run("WebSocketRealtime", func(t *testing.T) {
		srv := httptest.NewServer(router)
		defer srv.Close()
		wsURL := "ws" + strings.TrimPrefix(srv.URL, "http") + "/api/ws"

		// 1. Unauthenticated WebSocket dial must fail (401)
		_, resp, err := websocket.DefaultDialer.Dial(wsURL, nil)
		if err == nil {
			t.Fatalf("expected unauthenticated WS dial to fail")
		}
		if resp == nil || resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("expected HTTP 401 on unauthenticated WS dial, got %v", resp)
		}

		// 2. Authenticated WebSocket dial succeeds (101 Switching Protocols)
		hdr := http.Header{}
		hdr.Add("Cookie", "auth_token="+token)
		wsConn, _, err := websocket.DefaultDialer.Dial(wsURL, hdr)
		if err != nil {
			t.Fatalf("authenticated WS dial failed: %v", err)
		}
		defer wsConn.Close()
		_ = wsConn.SetReadDeadline(time.Now().Add(3 * time.Second))

		// 3. Submit public contact inquiry -> connected admin receives live contact:new & notification:new
		cRes, err := http.Post(srv.URL+"/api/public/contact", "application/json", strings.NewReader(`{"name":"WS Test Visitor","email":"ws-test@example.com","service":"Interior Finishing"}`))
		if err != nil {
			t.Fatalf("POST /api/public/contact failed: %v", err)
		}
		var created struct {
			Data struct {
				ID int `json:"id"`
			} `json:"data"`
		}
		_ = json.NewDecoder(cRes.Body).Decode(&created)
		cRes.Body.Close()

		seen := map[string]bool{}
		for i := 0; i < 2; i++ {
			var ev struct {
				Type string `json:"type"`
			}
			if err := wsConn.ReadJSON(&ev); err != nil {
				t.Fatalf("expected live WS event from public contact: %v", err)
			}
			seen[ev.Type] = true
		}
		if !seen["contact:new"] || !seen["notification:new"] {
			t.Fatalf("expected contact:new and notification:new WS events, got %+v", seen)
		}

		// Clean up test contact message and verify contact:updated event
		if created.Data.ID > 0 {
			delReq, _ := http.NewRequest(http.MethodDelete, srv.URL+"/api/contact-messages/"+jsonNumber(created.Data.ID), nil)
			delReq.AddCookie(&http.Cookie{Name: "auth_token", Value: token})
			delRes, _ := http.DefaultClient.Do(delReq)
			if delRes != nil {
				delRes.Body.Close()
			}
			var ev struct {
				Type string `json:"type"`
			}
			if err := wsConn.ReadJSON(&ev); err != nil || ev.Type != "contact:updated" {
				t.Fatalf("expected contact:updated WS event on delete, got %+v (err=%v)", ev, err)
			}
		}

		// 4. Verify direct chat event delivery through hub
		ctr.Realtime.PublishToUser(1, "chat:message", map[string]interface{}{"from_id": 2, "to_id": 1, "message": "hello ws"})
		var chatEv struct {
			Type string `json:"type"`
		}
		if err := wsConn.ReadJSON(&chatEv); err != nil || chatEv.Type != "chat:message" {
			t.Fatalf("expected chat:message WS event, got %+v (err=%v)", chatEv, err)
		}
	})
}

func jsonNumber(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}
