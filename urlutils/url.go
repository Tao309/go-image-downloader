package urlutils

import (
	"net/url"
	"path"
	"strings"
)

var allowedExtensions = map[string]struct{}{
	".jpg":  {},
	".jpeg": {},
	".png":  {},
	".webp": {},
}

func IsWebsiteUrl(value string) bool {
	parsedUrl, ok := parseUrl(value)
	if !ok {
		return false
	}

	ext := path.Ext(strings.ToLower(parsedUrl.Path))

	return ext == ""
}

func IsImageUrl(value string) bool {
	parsedUrl, isUrl := parseUrl(value)
	if !isUrl {
		return false
	}

	ext := path.Ext(parsedUrl.Path)

	_, allowed := allowedExtensions[strings.ToLower(ext)]

	return allowed
}

func parseUrl(value string) (parsedUrl *url.URL, isValidUrl bool) {
	u, err := url.ParseRequestURI(value)
	if err != nil {
		return nil, false
	}

	return u, (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}
