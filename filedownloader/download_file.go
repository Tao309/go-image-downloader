package file_downloader

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"sync/atomic"

	"github.com/Tao309/go-image-downloader/types"
)

var (
	Downloaded atomic.Int32
	Failed     atomic.Int32
)

func DownloadFile(imageSource types.ImageSource) error {
	return DownloadFileContext(context.Background(), imageSource)
}

func DownloadFileContext(ctx context.Context, imageSource types.ImageSource) error {
	err := withRetry(ctx, func(attemptCtx context.Context) error {
		return downloadOnce(attemptCtx, imageSource)
	})
	if err != nil {
		Failed.Add(1)
		return err
	}

	Downloaded.Add(1)
	return nil
}

func downloadOnce(ctx context.Context, imageSource types.ImageSource) error {
	imageURL := strings.TrimSpace(string(imageSource))
	if imageURL == "" {
		return fmt.Errorf("пустой URL изображения")
	}

	resp, err := doRequest(ctx, imageURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.ContentLength > maxImageSize {
		return fmt.Errorf(
			"изображение больше лимита %s: %s",
			formatSize(maxImageSize),
			imageURL,
		)
	}

	parsedURL, err := url.Parse(imageURL)
	if err != nil {
		return fmt.Errorf("некорректный URL %q: %w", imageURL, err)
	}

	fileName := fileNameFromURL(parsedURL)

	fmt.Println("Сохраняем ", "[", formatSize(resp.ContentLength), "]", fileName)

	savedName, err := saveResponse(FolderPath(), fileName, resp.Body, maxImageSize)
	if err != nil {
		return fmt.Errorf("сохранение %q: %w", fileName, err)
	}

	fmt.Println("Сохранено:", savedName)
	return nil
}
