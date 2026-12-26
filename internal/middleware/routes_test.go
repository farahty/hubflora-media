package middleware

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// A signed-in person's token may upload, crop and ask about a job. Every other
// route answers by bucket, key, id or workspace and takes the service key only.
func TestOnlyUploadCropAndJobTakeAPersonsToken(t *testing.T) {
	src, err := os.ReadFile("../../cmd/server/main.go")
	if err != nil {
		t.Fatal(err)
	}
	text := string(src)
	start := strings.Index(text, `r.Route("/api/v1/media"`)
	end := strings.Index(text, "// Start HTTP server")
	if start < 0 || end < start {
		t.Fatal("the media routes were not found in main.go")
	}
	open := map[string]bool{`Post("/upload"`: true, `Post("/crop"`: true, `Get("/job/{jobId}"`: true}
	route := regexp.MustCompile(`(Get|Post|Put|Patch|Delete)\("[^"]*"`)
	inGuardedGroup := false
	seen := 0
	for _, line := range strings.Split(text[start:end], "\n") {
		if strings.Contains(line, `r.Route("/{id}"`) {
			inGuardedGroup = false
		}
		if strings.Contains(line, "r.Use(middleware.RequireAPIKey)") {
			inGuardedGroup = true
		}
		found := route.FindString(line)
		if found == "" {
			continue
		}
		seen++
		if !open[found] && !inGuardedGroup && !strings.Contains(line, "middleware.RequireAPIKey") {
			t.Errorf("%s takes a person's token", found)
		}
	}
	if seen < 14 {
		t.Fatalf("read only %d routes: the test no longer sees them all", seen)
	}
}
