package file_downloader

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

func DownloadImagesByWebsiteUrl(url string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		url,
		nil,
	)
	if err != nil {
		return err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return fmt.Errorf("время ожидания запроса истекло: %w", err)
		}

		return fmt.Errorf("ошибка при получение страницы: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected HTTP status: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)

	if err != nil {
		return err
	}

	html := string(body)

	err = DownloadImages(html)
	if err != nil {
		return err
	}

	return nil
}
