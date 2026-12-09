package file_downloader

import (
	"fmt"
	"log"
	"os"
	"strings"
	"sync"

	"github.com/PuerkitoBio/goquery"
	"github.com/Tao309/go-image-downloader/types"
	"github.com/Tao309/go-image-downloader/urlutils"
)

const DownloadFilesLimit = 20

type downloadErrors struct {
	total  int
	failed int
	errs   []error
}

func (e *downloadErrors) Error() string {
	return fmt.Sprintf(
		"не удалось скачать %d из %d изображений",
		e.failed,
		e.total,
	)
}

func (e *downloadErrors) Unwrap() []error {
	return e.errs
}

func DownloadImages(html, baseURL string) error {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return fmt.Errorf("разбор HTML: %w", err)
	}

	images := doc.Find("img")
	if images.Length() == 0 {
		return fmt.Errorf("не найдены изображения")
	}

	baseURL = documentBaseURL(doc, baseURL)

	if err := os.MkdirAll(FolderPath(), 0755); err != nil {
		return fmt.Errorf("создание каталога результатов: %w", err)
	}

	ch := make(chan types.ImageSource)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var errs []error
	failed := 0

	for range workerCount {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for imageSource := range ch {
				if err := DownloadFile(imageSource); err != nil {
					mu.Lock()
					failed++
					errs = append(errs, fmt.Errorf("%s: %w", imageSource, err))
					mu.Unlock()

					log.Printf("ошибка загрузки %s: %v", imageSource, err)
				}
			}
		}()
	}

	count := 0
	skipped := 0
	seen := make(map[string]struct{})

	images.EachWithBreak(func(_ int, s *goquery.Selection) bool {
		if count >= DownloadFilesLimit {
			fmt.Println("Достигнут лимит скачивания файлов:", DownloadFilesLimit)
			return false
		}

		rawURL, ok := imageSource(s)
		if !ok {
			skipped++
			return true
		}

		imageURL, err := urlutils.ResolveURL(baseURL, rawURL)
		if err != nil {
			skipped++
			fmt.Printf("Пропуск %q: %v\n", rawURL, err)
			return true
		}

		if _, ok := seen[imageURL]; ok {
			skipped++
			return true
		}
		seen[imageURL] = struct{}{}

		ch <- types.ImageSource(imageURL)
		count++

		return true
	})

	close(ch)
	wg.Wait()

	fmt.Println("Найдено изображений:", images.Length())
	fmt.Println("Передано на скачивание:", count)

	if skipped > 0 {
		fmt.Println("Пропущено:", skipped)
	}

	if failed > 0 {
		return &downloadErrors{
			total:  count,
			failed: failed,
			errs:   errs,
		}
	}

	return nil
}

func imageSource(s *goquery.Selection) (string, bool) {
	for _, attr := range []string{"src", "data-src"} {
		value, exists := s.Attr(attr)
		value = strings.TrimSpace(value)

		if exists && value != "" {
			return value, true
		}
	}

	return "", false
}

func documentBaseURL(doc *goquery.Document, pageURL string) string {
	href, exists := doc.Find("base[href]").First().Attr("href")
	if !exists {
		return pageURL
	}

	resolved, err := urlutils.ResolveURL(pageURL, href)
	if err != nil {
		fmt.Println("Пропущен base href:", err)
		return pageURL
	}

	return resolved
}
