package api

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSum(t *testing.T) {
	router := http.NewServeMux()
	RegisterRoutes(router)

	req := httptest.NewRequest(http.MethodPost, "/sum", strings.NewReader(`{"numbers":[1,2,3,4]}`))
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	want := `{"result":10,"count":4}`
	if strings.TrimSpace(rec.Body.String()) != want {
		t.Fatalf("unexpected response: %s", rec.Body.String())
	}
}

func TestSumBadJSON(t *testing.T) {
	router := http.NewServeMux()
	RegisterRoutes(router)

	req := httptest.NewRequest(http.MethodPost, "/sum", strings.NewReader(`{bad json}`))
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func BenchmarkSumHandler(b *testing.B) {
	router := http.NewServeMux()
	RegisterRoutes(router)

	body := bytes.Repeat([]byte("1,"), 999)
	body = append([]byte(`{"numbers":[`), body...)
	body = append(body, []byte("1]}")...)

	b.ReportAllocs()
	b.ResetTimer()

	for range b.N {
		req := httptest.NewRequest(http.MethodPost, "/sum", bytes.NewReader(body))
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			b.Fatalf("expected 200, got %d", rec.Code)
		}
	}
}
