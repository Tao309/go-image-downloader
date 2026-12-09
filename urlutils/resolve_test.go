package urlutils

import (
	"errors"
	"testing"
)

func TestResolveURL(t *testing.T) {
	tests := []struct {
		name    string
		baseURL string
		rawURL  string
		want    string
		wantErr error
	}{
		{
			name:   "absolute URL",
			rawURL: "https://cdn.example.com/a.jpg",
			want:   "https://cdn.example.com/a.jpg",
		},
		{
			name:    "root relative URL",
			baseURL: "https://example.com/gallery/page",
			rawURL:  "/img/a.jpg",
			want:    "https://example.com/img/a.jpg",
		},
		{
			name:    "path relative URL",
			baseURL: "https://example.com/gallery/page",
			rawURL:  "../img/a.jpg",
			want:    "https://example.com/img/a.jpg",
		},
		{
			name:    "protocol relative URL",
			baseURL: "https://example.com/gallery/",
			rawURL:  "//cdn.example.com/a.jpg",
			want:    "https://cdn.example.com/a.jpg",
		},
		{
			name:    "query relative URL",
			baseURL: "https://example.com/gallery/",
			rawURL:  "?size=large",
			want:    "https://example.com/gallery/?size=large",
		},
		{
			name:    "unsupported scheme",
			rawURL:  "data:image/png;base64,AAAA",
			wantErr: ErrUnsupportedScheme,
		},
		{
			name:    "relative URL without base",
			rawURL:  "/img/a.jpg",
			wantErr: ErrRelativeWithoutBase,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ResolveURL(tt.baseURL, tt.rawURL)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("ResolveURL() error = %v, want %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("ResolveURL() unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("ResolveURL() = %q, want %q", got, tt.want)
			}
		})
	}
}
