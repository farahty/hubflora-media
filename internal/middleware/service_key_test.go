package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func serve(ac *AuthContext) int {
	reached := false
	h := RequireAPIKey(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reached = true; w.WriteHeader(http.StatusOK) }))
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/media/", nil)
	if ac != nil {
		req = req.WithContext(WithAuthContext(req.Context(), ac))
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if reached != (rec.Code == http.StatusOK) {
		panic("handler reach and status disagree")
	}
	return rec.Code
}

func TestRequireAPIKey(t *testing.T) {
	if got := serve(&AuthContext{UserID: "svc", AuthMethod: "apikey"}); got != http.StatusOK {
		t.Fatalf("service key: got %d, want 200", got)
	}
	if got := serve(&AuthContext{UserID: "u1", OrganizationID: "org1", AuthMethod: "jwt"}); got != http.StatusForbidden {
		t.Fatalf("user JWT: got %d, want 403", got)
	}
	if got := serve(nil); got != http.StatusForbidden {
		t.Fatalf("no auth context: got %d, want 403", got)
	}
}
