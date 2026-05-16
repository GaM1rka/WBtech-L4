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

func TestSumNumbers(t *testing.T) {
	tests := []struct {
		name      string
		body      string
		wantSum   int
		wantCount int
	}{
		{
			name:      "compact json",
			body:      `{"numbers":[1,2,3,4]}`,
			wantSum:   10,
			wantCount: 4,
		},
		{
			name:      "spaces and negative numbers",
			body:      `{ "numbers" : [10, -2, 5] }`,
			wantSum:   13,
			wantCount: 3,
		},
		{
			name:      "empty numbers",
			body:      `{"numbers":[]}`,
			wantSum:   0,
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotSum, gotCount, err := sumNumbers([]byte(tt.body))
			if err != nil {
				t.Fatalf("sumNumbers failed: %v", err)
			}
			if gotSum != tt.wantSum || gotCount != tt.wantCount {
				t.Fatalf("sumNumbers() = (%d, %d), want (%d, %d)", gotSum, gotCount, tt.wantSum, tt.wantCount)
			}
		})
	}
}

func TestSumNumbersInvalid(t *testing.T) {
	invalid := []string{
		`{}`,
		`{"numbers":`,
		`{"numbers":[1,]}`,
		`{"numbers":[true]}`,
	}

	for _, body := range invalid {
		t.Run(body, func(t *testing.T) {
			if _, _, err := sumNumbers([]byte(body)); err == nil {
				t.Fatal("expected error")
			}
		})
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

func BenchmarkSumNumbers(b *testing.B) {
	body := bytes.Repeat([]byte("1,"), 999)
	body = append([]byte(`{"numbers":[`), body...)
	body = append(body, []byte("1]}")...)

	b.ReportAllocs()
	b.ResetTimer()

	for range b.N {
		sum, count, err := sumNumbers(body)
		if err != nil {
			b.Fatal(err)
		}
		if sum != 1000 || count != 1000 {
			b.Fatalf("unexpected result: sum=%d count=%d", sum, count)
		}
	}
}

func BenchmarkWriteSumResponse(b *testing.B) {
	writer := discardResponseWriter{header: make(http.Header)}

	b.ReportAllocs()

	for range b.N {
		writeSumResponse(writer, 1000, 1000)
	}
}

type discardResponseWriter struct {
	header http.Header
}

func (w discardResponseWriter) Header() http.Header {
	return w.header
}

func (w discardResponseWriter) Write(body []byte) (int, error) {
	return len(body), nil
}

func (w discardResponseWriter) WriteHeader(_ int) {}
