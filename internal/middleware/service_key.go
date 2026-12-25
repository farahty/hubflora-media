package middleware

import "net/http"

// RequireAPIKey lets a request through only when it was authenticated with the service API key.
//
// A user's JWT proves who signed in and which workspace is active, nothing more. The routes behind this
// middleware take a bucket and an object key straight from the request (delete, presigned links, direct
// download, variant tools), so a JWT holder — any staff member of any workspace — could otherwise reach
// another workspace's files, or another bucket. The HubFlora app calls them only from its server, with the
// service key; browsers only upload and crop.
func RequireAPIKey(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !IsServiceCall(r) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"error":"this endpoint needs the service API key"}`))
			return
		}
		next.ServeHTTP(w, r)
	})
}

// IsServiceCall reports whether the request was authenticated with the service API key (not a user's JWT).
func IsServiceCall(r *http.Request) bool {
	ac := GetAuthContext(r.Context())
	return ac != nil && ac.AuthMethod == "apikey"
}
