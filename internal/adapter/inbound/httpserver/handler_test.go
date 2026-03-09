package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dokshor/initiative/internal/core/domain"
	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.ReleaseMode)
}

// --- Stub service ---

type stubService struct {
	result domain.DashboardResult
	err    error
}

func (s *stubService) GetDashboard(_ context.Context, _ int) (domain.DashboardResult, error) {
	return s.result, s.err
}

// --- Helper to setup router for tests ---

func setupRouter(svc *stubService) *gin.Engine {
	r := gin.New()
	handler := NewDashboardHandler(svc)
	r.GET("/dashboard/:id", handler.Handle)
	return r
}

// --- Handler functional tests ---

func TestDashboardHandler_HappyPath(t *testing.T) {
	svc := &stubService{
		result: domain.DashboardResult{
			ID:               1,
			FullName:         "Fabian Ramirez",
			Status:           "Rookie",
			PendingTaskCount: 2,
			NextUrgentTask:   "Do something important",
			HasUrgentTask:    true,
		},
	}

	router := setupRouter(svc)
	req := httptest.NewRequest(http.MethodGet, "/dashboard/1", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	ct := rec.Header().Get("Content-Type")
	// Gin adds charset=utf-8 by default
	if ct != "application/json; charset=utf-8" && ct != "application/json" {
		t.Errorf("Content-Type = %q, want %q", ct, "application/json; charset=utf-8")
	}

	var body dashboardJSON
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if body.ID != 1 {
		t.Errorf("id = %d, want 1", body.ID)
	}
	if body.FullName != "Fabian Ramirez" {
		t.Errorf("full_name = %q, want %q", body.FullName, "Fabian Ramirez")
	}
	if body.Status != "Rookie" {
		t.Errorf("status = %q, want %q", body.Status, "Rookie")
	}
	if body.PendingTaskCount != 2 {
		t.Errorf("pending_task_count = %d, want 2", body.PendingTaskCount)
	}
	if body.NextUrgentTask == nil || *body.NextUrgentTask != "Do something important" {
		t.Errorf("next_urgent_task = %v, want %q", body.NextUrgentTask, "Do something important")
	}
	if body.ErrorWarning != nil {
		t.Errorf("error_warning = %v, want nil", body.ErrorWarning)
	}
}

func TestDashboardHandler_PartialFailure(t *testing.T) {
	warning := "Todos Unavailable"
	svc := &stubService{
		result: domain.DashboardResult{
			ID:       2,
			FullName: "Alice Smith",
			Status:   "Rookie",
			Warning:  warning,
		},
	}

	router := setupRouter(svc)
	req := httptest.NewRequest(http.MethodGet, "/dashboard/2", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var body dashboardJSON
	json.NewDecoder(rec.Body).Decode(&body)

	if body.ErrorWarning == nil || *body.ErrorWarning != warning {
		t.Errorf("error_warning = %v, want %q", body.ErrorWarning, warning)
	}
	if body.NextUrgentTask != nil {
		t.Errorf("next_urgent_task = %v, want nil", body.NextUrgentTask)
	}
}

func TestDashboardHandler_NoPendingTodos(t *testing.T) {
	svc := &stubService{
		result: domain.DashboardResult{
			ID:       4,
			FullName: "Bob Jones",
			Status:   "Rookie",
		},
	}

	router := setupRouter(svc)
	req := httptest.NewRequest(http.MethodGet, "/dashboard/4", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	var body dashboardJSON
	json.NewDecoder(rec.Body).Decode(&body)

	if body.PendingTaskCount != 0 {
		t.Errorf("pending_task_count = %d, want 0", body.PendingTaskCount)
	}
	if body.NextUrgentTask != nil {
		t.Errorf("next_urgent_task should be null, got %v", body.NextUrgentTask)
	}
}

func TestDashboardHandler_ServiceError(t *testing.T) {
	svc := &stubService{err: errors.New("upstream failed")}

	router := setupRouter(svc)
	req := httptest.NewRequest(http.MethodGet, "/dashboard/1", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusBadGateway)
	}
}

func TestDashboardHandler_MethodNotAllowed(t *testing.T) {
	methods := []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch}

	for _, method := range methods {
		t.Run(method, func(t *testing.T) {
			router := setupRouter(&stubService{})
			req := httptest.NewRequest(method, "/dashboard/1", nil)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			// Gin returns 404 by default if route doesn't accept the method,
			// unless HandleMethodNotAllowed is true.
			// Default engine returns 404 for methods not registered unless explicitly configured.
			if rec.Code != http.StatusNotFound && rec.Code != http.StatusMethodNotAllowed {
				t.Errorf("status = %d, want 404 or 405", rec.Code)
			}
		})
	}
}

func TestDashboardHandler_InvalidID(t *testing.T) {
	tests := []struct {
		name string
		path string
		want int
	}{
		{name: "non-numeric id", path: "/dashboard/abc", want: http.StatusBadRequest},
		{name: "id below range", path: "/dashboard/0", want: http.StatusBadRequest},
		{name: "id above range", path: "/dashboard/9", want: http.StatusBadRequest},
		{name: "negative id", path: "/dashboard/-1", want: http.StatusBadRequest},
		{name: "float id", path: "/dashboard/1.5", want: http.StatusBadRequest},
		// Paths that don't match the route are 404 in Gin
		{name: "empty id", path: "/dashboard/", want: http.StatusNotFound},
		{name: "extra segments", path: "/dashboard/1/extra", want: http.StatusNotFound},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			router := setupRouter(&stubService{})
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != tc.want {
				t.Errorf("status = %d, want %d", rec.Code, tc.want)
			}
		})
	}
}

func TestDashboardHandler_ValidIDs(t *testing.T) {
	svc := &stubService{
		result: domain.DashboardResult{ID: 1, FullName: "Test User", Status: "Rookie"},
	}

	for _, id := range []string{"1", "2", "3", "4", "5", "6", "7", "8"} {
		t.Run("id_"+id, func(t *testing.T) {
			router := setupRouter(svc)
			req := httptest.NewRequest(http.MethodGet, "/dashboard/"+id, nil)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Errorf("status = %d, want %d for id %s", rec.Code, http.StatusOK, id)
			}
		})
	}
}
