package processing

// AllowedMimeTypes is the whitelist of MIME types accepted for upload.
// Matches the TS enhanced-upload validation.
var AllowedMimeTypes = map[string]bool{
	// Images
	"image/jpeg":    true,
	"image/png":     true,
	"image/gif":     true,
	"image/webp":    true,
	"image/avif":    true,
	"image/svg+xml": true,
	"image/tiff":    true,
	"image/bmp":     true,

	// Videos
	"video/mp4":       true,
	"video/webm":      true,
	"video/quicktime": true,
	"video/x-msvideo": true,

	// Audio
	"audio/mpeg": true,
	"audio/wav":  true,
	"audio/ogg":  true,
	"audio/webm": true,

	// Documents
	"application/pdf":    true,
	"application/msword": true,
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document": true,
	"application/vnd.ms-excel": true,
	"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet": true,
}

// ServiceMimeTypes are the text types only the service key may store: the public API's import and export files. A
// person's upload never holds one.
var ServiceMimeTypes = map[string]bool{
	"text/plain":           true,
	"text/csv":             true,
	"application/json":     true,
	"application/x-ndjson": true,
}

// ServiceTextType is the type a service upload detected as plain text is stored with: the one the app named, when it
// is one of ServiceMimeTypes. Empty when the file is not such a text file.
func ServiceTextType(detected, named string) string {
	if detected != "text/plain" {
		return ""
	}
	if ServiceMimeTypes[named] {
		return named
	}
	return detected
}

// ServiceFontTypes are the font files only the service key may store: an imported web page keeps its own fonts. The type
// is the one read from the file's first bytes, never the one it is sent with.
var ServiceFontTypes = map[string]bool{
	"font/woff2": true,
	"font/woff":  true,
	"font/ttf":   true,
	"font/otf":   true,
}

// ServiceOnlyType is the type a service upload is stored with when a person's upload could not hold it: a text file or
// a font. Empty for everything else.
func ServiceOnlyType(detected, named string) string {
	if ServiceFontTypes[detected] {
		return detected
	}
	return ServiceTextType(detected, named)
}

// IsAllowedMimeType checks if a MIME type is in the upload whitelist.
func IsAllowedMimeType(mimeType string) bool {
	return AllowedMimeTypes[mimeType]
}
