package file_downloader

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"sync/atomic"
	"time"

	"github.com/Tao309/go-image-downloader/types"
)

var Downloaded atomic.Int32

func DownloadFile(imageSource types.ImageSource) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	imageUrl := string(imageSource)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		imageUrl,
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

		return fmt.Errorf("ошибка при скачивании: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ошибка скачивания "+imageUrl+": %s", resp.Status)
	}

	parsedURL, err := url.Parse(imageUrl)
	if err != nil {
		return fmt.Errorf("ошибка парсинга src: %s", imageUrl)
	}

	fmt.Println("Сохраняем ", "[", formatSize(resp.ContentLength), "]", path.Base(parsedURL.Path))

	file, err := os.Create(FolderPath() + "/" + path.Base(parsedURL.Path))
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = io.Copy(file, resp.Body)
	if err != nil {
		return fmt.Errorf("ошибка сохранения изображения: %w", err)
	}

	Downloaded.Add(1)
	return nil
}
