package file_downloader

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFileNameFromURL(t *testing.T) {
	tests := []struct {
		rawURL string
		want   string
	}{
		{rawURL: "https://example.com/a.jpg", want: "a.jpg"},
		{rawURL: "https://example.com/path/photo.webp?size=large", want: "photo.webp"},
		{rawURL: "https://example.com/", want: "image"},
		{rawURL: "https://example.com/path/", want: "image"},
		{rawURL: "https://example.com/a:b.jpg", want: "a_b.jpg"},
	}

	for _, tt := range tests {
		t.Run(tt.rawURL, func(t *testing.T) {
			parsed, err := url.Parse(tt.rawURL)
			if err != nil {
				t.Fatalf("url.Parse(): %v", err)
			}

			if got := fileNameFromURL(parsed); got != tt.want {
				t.Fatalf("fileNameFromURL() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSaveResponseUsesUniqueNames(t *testing.T) {
	dir := t.TempDir()

	firstName, err := saveResponse(dir, "photo.jpg", strings.NewReader("one"), 100)
	if err != nil {
		t.Fatalf("first saveResponse(): %v", err)
	}

	secondName, err := saveResponse(dir, "photo.jpg", strings.NewReader("two"), 100)
	if err != nil {
		t.Fatalf("second saveResponse(): %v", err)
	}

	if firstName != "photo.jpg" {
		t.Fatalf("first file name = %q, want %q", firstName, "photo.jpg")
	}
	if secondName != "photo_1.jpg" {
		t.Fatalf("second file name = %q, want %q", secondName, "photo_1.jpg")
	}

	content, err := os.ReadFile(filepath.Join(dir, secondName))
	if err != nil {
		t.Fatalf("ReadFile(): %v", err)
	}
	if string(content) != "two" {
		t.Fatalf("saved content = %q, want %q", content, "two")
	}
}

func TestSaveResponseRejectsOversizedFile(t *testing.T) {
	dir := t.TempDir()

	if _, err := saveResponse(dir, "photo.jpg", strings.NewReader("too large"), 3); err == nil {
		t.Fatal("saveResponse() expected an error for an oversized file")
	}
}
