package urlutils

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

var (
	ErrEmptyURL            = errors.New("пустой URL")
	ErrUnsupportedScheme   = errors.New("неподдерживаемая схема URL")
	ErrRelativeWithoutBase = errors.New("относительный URL без базового адреса")
)

// ResolveURL приводит rawURL к абсолютному http/https-адресу.
// Если rawURL относительный, он разрешается относительно baseURL.
func ResolveURL(baseURL, rawURL string) (string, error) {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return "", ErrEmptyURL
	}

	ref, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("некорректный URL %q: %w", rawURL, err)
	}

	if ref.Scheme != "" &&
		!strings.EqualFold(ref.Scheme, "http") &&
		!strings.EqualFold(ref.Scheme, "https") {
		return "", fmt.Errorf("%w: %s", ErrUnsupportedScheme, ref.Scheme)
	}

	if ref.Scheme == "" && ref.Host == "" && ref.Path == "" && ref.RawQuery == "" {
		return "", fmt.Errorf("ссылка не содержит адреса: %q", rawURL)
	}

	if ref.IsAbs() {
		return ref.String(), nil
	}

	if baseURL == "" {
		return "", fmt.Errorf("%w: %s", ErrRelativeWithoutBase, rawURL)
	}

	base, err := url.Parse(baseURL)
	if err != nil {
		return "", fmt.Errorf("некорректный базовый URL %q: %w", baseURL, err)
	}

	resolved := base.ResolveReference(ref)
	if resolved.Scheme != "http" && resolved.Scheme != "https" {
		return "", fmt.Errorf("%w: %s", ErrUnsupportedScheme, resolved.Scheme)
	}

	return resolved.String(), nil
}
