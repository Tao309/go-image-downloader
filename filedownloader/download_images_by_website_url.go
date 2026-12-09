package file_downloader

import (
	"context"
	"fmt"
	"io"
)

func DownloadImagesByWebsiteUrl(pageURL string) error {
	return DownloadImagesByWebsiteUrlContext(context.Background(), pageURL)
}

func DownloadImagesByWebsiteUrlContext(ctx context.Context, pageURL string) error {
	var (
		html     []byte
		finalURL string
	)

	err := withRetry(ctx, func(attemptCtx context.Context) error {
		var err error
		html, finalURL, err = fetchPage(attemptCtx, pageURL)
		return err
	})
	if err != nil {
		return err
	}

	return DownloadImages(string(html), finalURL)
}

func fetchPage(ctx context.Context, pageURL string) ([]byte, string, error) {
	resp, err := doRequest(ctx, pageURL)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()

	finalURL := pageURL
	if resp.Request != nil && resp.Request.URL != nil {
		finalURL = resp.Request.URL.String()
	}

	if resp.ContentLength > maxPageSize {
		return nil, finalURL, fmt.Errorf(
			"страница больше лимита %s",
			formatSize(maxPageSize),
		)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxPageSize+1))
	if err != nil {
		return nil, finalURL, fmt.Errorf("чтение страницы: %w", err)
	}

	if int64(len(body)) > maxPageSize {
		return nil, finalURL, fmt.Errorf(
			"страница больше лимита %s",
			formatSize(maxPageSize),
		)
	}

	return body, finalURL, nil
}
