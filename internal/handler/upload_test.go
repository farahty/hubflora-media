package handler

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/farahty/hubflora-media/internal/config"
	"github.com/farahty/hubflora-media/internal/middleware"
	"github.com/farahty/hubflora-media/internal/processing"
)

func TestUploadFolder(t *testing.T) {
	person := &middleware.AuthContext{UserID: "u1", OrganizationID: "org_a", OrgSlug: "acme", AuthMethod: "jwt"}
	if slug, _, reason := uploadFolder(person, false, "other"); slug != "acme" || reason != "" {
		t.Fatalf("a person's file went to %q (%s), want their token's workspace", slug, reason)
	}
	for name, ac := range map[string]*middleware.AuthContext{
		"no workspace": {UserID: "u1", AuthMethod: "jwt"},
		"no slug":      {UserID: "u1", OrganizationID: "org_a", AuthMethod: "jwt"},
	} {
		if slug, status, _ := uploadFolder(ac, false, "other"); slug != "" || status != http.StatusForbidden {
			t.Errorf("%s: got %q, %d", name, slug, status)
		}
	}
	app := &middleware.AuthContext{UserID: "u1", AuthMethod: "apikey"}
	if slug, _, reason := uploadFolder(app, true, "acme"); slug != "acme" || reason != "" {
		t.Errorf("the app names the folder: got %q (%s)", slug, reason)
	}
	if _, status, _ := uploadFolder(app, true, ""); status != http.StatusBadRequest {
		t.Errorf("no folder at all: got %d", status)
	}
}

func uploadRequest(t *testing.T, name, contentType string, content []byte, ac *middleware.AuthContext) *http.Request {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreatePart(map[string][]string{
		"Content-Disposition": {`form-data; name="file"; filename="` + name + `"`},
		"Content-Type":        {contentType},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = part.Write(content)
	_ = form.WriteField("orgSlug", "acme")
	_ = form.Close()
	r := httptest.NewRequest(http.MethodPost, "/api/v1/media/upload", &body)
	r.Header.Set("Content-Type", form.FormDataContentType())
	return r.WithContext(middleware.WithAuthContext(r.Context(), ac))
}

func TestUploadRefusesBeforeStoring(t *testing.T) {
	person := &middleware.AuthContext{UserID: "u1", OrganizationID: "org_a", OrgSlug: "acme", AuthMethod: "jwt"}
	h := Upload(&config.Config{MaxUploadSize: 1 << 20, MinioDefaultBucket: "media"}, nil, processing.NewProcessor(), nil, nil, nil)
	// A 20 000 × 20 000 picture whose file is a few bytes: only the PNG header says how large it is.
	hugeSVG := []byte(`<?xml version="1.0"?><svg xmlns="http://www.w3.org/2000/svg" width="20000" height="20000"></svg>`)
	cases := map[string]struct {
		r    *http.Request
		want int
	}{
		"over the limit":           {uploadRequest(t, "a.pdf", "application/pdf", append([]byte("%PDF-1.7\n"), make([]byte, 3<<20)...), person), http.StatusRequestEntityTooLarge},
		"just over, inside a form": {uploadRequest(t, "a.pdf", "application/pdf", append([]byte("%PDF-1.7\n"), make([]byte, 1<<20)...), person), http.StatusRequestEntityTooLarge},
		"a huge picture":           {uploadRequest(t, "a.svg", "image/svg+xml", hugeSVG, person), http.StatusBadRequest},
		"a person's text file":     {uploadRequest(t, "a.csv", "text/csv", []byte("name,email\nA,b\n"), person), http.StatusBadRequest},
	}
	for name, c := range cases {
		w := httptest.NewRecorder()
		h(w, c.r)
		if w.Code != c.want {
			t.Errorf("%s: got %d %s, want %d", name, w.Code, strings.TrimSpace(w.Body.String()), c.want)
		}
	}
}
