package httpmock

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestServer(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello from http-mock-server!"))
	})
	handler.ServeHTTP(w, req)

	if w.Body.String() != "Hello from http-mock-server!" {
		t.Errorf("Expected 'Hello from http-mock-server!', got %s", w.Body.String())
	}
}
