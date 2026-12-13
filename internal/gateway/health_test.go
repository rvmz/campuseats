package gateway

import (
	"testing"
	"net/http/httptest"
	"net/http"
	"bytes"
)

func TestHealth(t *testing.T) {

	// SERVICE_URL constant is defined in "<service_name>/service.go"
    req := httptest.NewRequest(http.MethodGet, SERVICE_URL, nil)
    rec := httptest.NewRecorder()
    NewMux().ServeHTTP(rec, req)

    if rec.Code != http.StatusOK {
        t.Fatalf("status %d", rec.Code)
    }
    if !bytes.Contains(rec.Body.Bytes(), []byte(`"status":"ok"`)) {
        t.Fatalf("body %s", rec.Body.Bytes())
    }
}
