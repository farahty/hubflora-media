package storage

import (
	"regexp"
	"testing"
)

func TestFolderNamesCannotBeGuessed(t *testing.T) {
	a, b := GenerateTimestampedFolderName("INV-0001.pdf"), GenerateTimestampedFolderName("INV-0001.pdf")
	if a == b {
		t.Fatal("two uploads share a folder")
	}
	if !regexp.MustCompile(`^[^/]+-\d{13}-[0-9a-f]{32}$`).MatchString(a) {
		t.Errorf("unexpected folder name %q", a)
	}
}
