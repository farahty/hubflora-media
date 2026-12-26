package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestTheLimitIsForPeopleNotForTheApp(t *testing.T) {
	h := NewRateLimiter(2, time.Minute).Middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }))
	send := func(ac *AuthContext) int {
		r := httptest.NewRequest("POST", "/", nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r.WithContext(WithAuthContext(r.Context(), ac)))
		return w.Code
	}
	person, app := &AuthContext{UserID: "u1", AuthMethod: "jwt"}, &AuthContext{UserID: "u1", AuthMethod: "apikey"}
	for i := 0; i < 2; i++ {
		if got := send(person); got != http.StatusOK {
			t.Fatalf("upload %d: %d", i+1, got)
		}
	}
	if got := send(person); got != http.StatusTooManyRequests {
		t.Errorf("the third upload in a minute: %d", got)
	}
	for i := 0; i < 5; i++ {
		if got := send(app); got != http.StatusOK {
			t.Fatalf("the app was limited: %d", got)
		}
	}
}

func TestLimitKeyCountsThePerson(t *testing.T) {
	person := &AuthContext{UserID: "u1", AuthMethod: "jwt"}
	a := httptest.NewRequest("POST", "/", nil)
	a.RemoteAddr = "203.0.113.5:4000"
	b := httptest.NewRequest("POST", "/", nil)
	b.RemoteAddr = "198.51.100.7"
	a, b = a.WithContext(WithAuthContext(a.Context(), person)), b.WithContext(WithAuthContext(b.Context(), person))
	if limitKey(a) != limitKey(b) {
		t.Errorf("one person counted twice: %q, %q", limitKey(a), limitKey(b))
	}
	c := httptest.NewRequest("POST", "/", nil)
	c.RemoteAddr = "203.0.113.5:4001"
	if got := limitKey(c); got != "203.0.113.5" {
		t.Errorf("an address is counted with its port: %q", got)
	}
}
