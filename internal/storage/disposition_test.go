package storage

import "testing"

func TestContentDispositionFor(t *testing.T) {
	for _, ct := range []string{"image/svg+xml", "IMAGE/SVG+XML", "image/svg+xml; charset=utf-8", "text/html", "application/xml"} {
		if got := ContentDispositionFor(ct); got != "attachment" {
			t.Errorf("%q: got %q, want attachment", ct, got)
		}
	}
	for _, ct := range []string{"image/png", "image/jpeg", "image/webp", "video/mp4", "application/pdf", ""} {
		if got := ContentDispositionFor(ct); got != "" {
			t.Errorf("%q: got %q, want none", ct, got)
		}
	}
}
