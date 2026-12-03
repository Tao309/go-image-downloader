package file_downloader

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/Tao309/go-image-downloader/types"
)

const DownloadFilesLimit = 20

var Downloaded atomic.Int32

func DownloadFile(imageSource types.ImageSource) error {
	imageUrl := string(imageSource)

	resp, err := http.Get(imageUrl)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ошибка скачивания: %s", resp.Status)
	}

	parsedURL, err := url.Parse(imageUrl)
	if err != nil {
		log.Fatal("Ошибка парсинга src", err)
		return err
	}

	file, err := os.Create(FolderPath() + "/" + path.Base(parsedURL.Path))
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = io.Copy(file, resp.Body)

	Downloaded.Add(1)
	return err
}

func DownloadImagesByWebsiteUrl(url string) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)

	if err != nil {
		return err
	}

	html := string(body)

	fmt.Println("html: ", html)

	err = DownloadImages(html)
	if err != nil {
		return err
	}

	return nil
}

func DownloadImages(html string) error {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return fmt.Errorf("ошибка получения ридера %w", err)
	}

	if doc.Find("img").Length() <= 0 {
		return fmt.Errorf("не найдены изображения в вашем контенте %w", err)
	}

	fmt.Println("Скачивание...")

	// Проверяем папку
	folderName := FolderPath()
	err = os.MkdirAll(folderName, 0755)
	if err != nil {
		log.Fatal(err)
	}

	ch := make(chan types.ImageSource)
	var wg sync.WaitGroup

	doc.Find("img").EachWithBreak(func(i int, s *goquery.Selection) bool {
		if i > DownloadFilesLimit {
			fmt.Println("Достигнут лимит скачивания файлов: ", DownloadFilesLimit)
			return false
		}

		src, exists := s.Attr("src")
		if !exists {
			fmt.Println("Не корректный путь", src)
			return true
		}

		go func() {
			wg.Add(1)

			ch <- types.ImageSource(src)
		}()

		return true
	})

	limitRoutines := max(runtime.NumCPU(), 4)

	for range limitRoutines {
		go func() {
			for imageSource := range ch {
				if err := DownloadFile(imageSource); err != nil {
					log.Println(err)

					Downloaded.Add(-1)
					continue
				}

				wg.Done()
			}
		}()
	}

	wg.Wait()
	close(ch)

	return nil
}

func FolderPath() string {
	return "images-" + time.Now().Format("2006-01-02")
}
