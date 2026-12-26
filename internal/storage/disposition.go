package storage

import "strings"

// ContentDispositionFor is the Content-Disposition a stored object is served with. An SVG is a document that can
// run script, and the storage host cannot add nosniff or a sandbox policy itself (the bucket only serves the
// object's own headers), so an SVG opened directly downloads instead of rendering as a page on the storage domain.
// <img>, CSS backgrounds and favicons ignore Content-Disposition, so pages that show the SVG are unchanged.
func ContentDispositionFor(contentType string) string {
	switch strings.ToLower(strings.TrimSpace(strings.SplitN(contentType, ";", 2)[0])) {
	case "image/svg+xml", "text/html", "application/xhtml+xml", "text/xml", "application/xml",
		"text/plain", "text/csv", "application/json", "application/x-ndjson":
		return "attachment"
	}
	return ""
}
