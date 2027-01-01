package processing

import (
	"context"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestPixelLimit(t *testing.T) {
	if checkPixels(12000, 8000) != nil {
		t.Error("a 96-megapixel photo is refused")
	}
	if checkPixels(20000, 20000) == nil {
		t.Error("a 400-megapixel picture is accepted")
	}
	if checkPixels(1<<31-1, 1<<31-1) == nil {
		t.Error("the product overflowed")
	}
}

func TestScaledSize(t *testing.T) {
	if w, h, err := scaledSize(1000, 500, 2); err != nil || w != 2000 || h != 1000 {
		t.Errorf("got %d × %d, %v", w, h, err)
	}
	for _, scale := range []float64{1000, 1e300, 0.0001, -1} {
		if _, _, err := scaledSize(1000, 500, scale); err == nil {
			t.Errorf("scale %v is accepted", scale)
		}
	}
}

func TestServiceTextType(t *testing.T) {
	for _, c := range [][3]string{
		{"text/plain", "text/csv", "text/csv"},
		{"text/plain", "application/x-ndjson", "application/x-ndjson"},
		{"text/plain", "text/html", "text/plain"},
		{"text/html", "text/csv", ""},
		{"image/png", "text/csv", ""},
	} {
		if got := ServiceTextType(c[0], c[1]); got != c[2] {
			t.Errorf("ServiceTextType(%q, %q) = %q, want %q", c[0], c[1], got, c[2])
		}
	}
	if IsAllowedMimeType("text/csv") || IsAllowedMimeType("text/plain") {
		t.Error("a person's upload may hold a text file")
	}
}

func TestServiceOnlyTypeTakesFonts(t *testing.T) {
	pad := strings.Repeat("\x00", 64)
	for head, want := range map[string]string{
		"wOF2":             "font/woff2",
		"wOFF":             "font/woff",
		"\x00\x01\x00\x00": "font/ttf",
		"OTTO":             "font/otf",
	} {
		detected := http.DetectContentType([]byte(head + pad))
		if got := ServiceOnlyType(detected, "text/csv"); got != want {
			t.Errorf("%q: got %q, want %q", head, got, want)
		}
		if IsAllowedMimeType(detected) {
			t.Errorf("a person's upload may hold %q", detected)
		}
	}
	if got := ServiceOnlyType("application/octet-stream", "font/woff2"); got != "" {
		t.Errorf("a file that is not a font passed as %q", got)
	}
	if got := ServiceOnlyType("text/plain", "text/csv"); got != "text/csv" {
		t.Errorf("text files: got %q", got)
	}
}

func TestVideoToolsOpenOnlyVideos(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg is not installed")
	}
	dir := t.TempDir()
	for _, kind := range []string{"mp4", "webm", "mov", "avi"} {
		video := filepath.Join(dir, "clip."+kind)
		args := []string{"-v", "error", "-f", "lavfi", "-i", "testsrc=duration=2:size=64x48:rate=5"}
		if kind == "webm" {
			args = append(args, "-c:v", "libvpx")
		}
		if out, err := exec.Command("ffmpeg", append(args, video)...).CombinedOutput(); err != nil {
			t.Fatalf("make a %s: %v %s", kind, err, out)
		}
		data, err := os.ReadFile(video)
		if err != nil {
			t.Fatal(err)
		}
		meta, err := ExtractVideoMetadata(context.Background(), data)
		if err != nil || meta.Width != 64 || meta.Height != 48 {
			t.Errorf("%s metadata: %+v, %v", kind, meta, err)
		}
		if png, err := ExtractVideoThumbnail(context.Background(), data); err != nil || len(png) == 0 {
			t.Errorf("%s thumbnail: %d bytes, %v", kind, len(png), err)
		}
	}
	other := filepath.Join(dir, "clip.mp4")
	for name, playlist := range map[string]string{
		"hls":    "#EXTM3U\n#EXT-X-TARGETDURATION:2\n#EXTINF:2,\nfile://" + other + "\n#EXT-X-ENDLIST\n",
		"concat": "ffconcat version 1.0\nfile '" + other + "'\n",
	} {
		if meta, err := ExtractVideoMetadata(context.Background(), []byte(playlist)); err == nil && meta.Width > 0 {
			t.Errorf("a %s playlist was opened: %+v", name, meta)
		}
		if png, err := ExtractVideoThumbnail(context.Background(), []byte(playlist)); err == nil {
			t.Errorf("a %s playlist gave a picture of %d bytes", name, len(png))
		}
	}
}
