package file_downloader

import (
	"fmt"
	"log"
	"os"
	"strings"
	"sync"

	"github.com/PuerkitoBio/goquery"
	"github.com/Tao309/go-image-downloader/types"
)

const DownloadFilesLimit = 20

func DownloadImages(html string) error {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return fmt.Errorf("ошибка получения ридера %w", err)
	}

	if doc.Find("img").Length() <= 0 {
		return fmt.Errorf("не найдены изображения")
	}

	// Проверяем папку
	folderName := FolderPath()
	if err = os.MkdirAll(folderName, 0755); err != nil {
		return fmt.Errorf("ошибка создания папки: %w", err)
	}

	ch := make(chan types.ImageSource)
	var wg sync.WaitGroup

	for range 4 {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for imageSource := range ch {
				if err := DownloadFile(imageSource); err != nil {
					log.Println(err)
					continue
				}
			}
		}()
	}

	count := 0

	doc.Find("img").EachWithBreak(func(i int, s *goquery.Selection) bool {
		src, exists := s.Attr("src")

		if !exists || src == "" {
			src, exists = s.Attr("data-src")

			if !exists || src == "" {
				return true
			}
		}

		if count >= DownloadFilesLimit {
			fmt.Println("Достигнут лимит скачивания файлов: ", DownloadFilesLimit)
			return false
		}

		ch <- types.ImageSource(src)
		count++

		return true
	})

	close(ch)
	wg.Wait()

	fmt.Println("Найдено изображений:", doc.Find("img").Length())
	fmt.Println("Передано на скачивание:", count)

	return nil
}
