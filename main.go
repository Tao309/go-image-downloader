package main

import (
	"bufio"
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
)

type imageData struct {
	source string
	path   string
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("=== Добро пожаловать в image-downloader! ===")
	fmt.Println("Вставь HTML-код с изображениями и нажмите \"ввод\" (enter):")

	var html strings.Builder

	for scanner.Scan() {
		line := scanner.Text()

		html.WriteString(line)
		fmt.Println(">>> Начинаем скачивание")
		break
	}

	fmt.Println(">>> Начало")
	showImages(html.String())
	fmt.Println("<<< Конец")
}

func showImages(html string) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		panic(err)
	}

	// Проверяем папку
	folderName := "images-" + time.Now().Format("2006-01-02")
	err = os.MkdirAll(folderName, 0755)
	if err != nil {
		log.Fatal(err)
	}

	var downloaded atomic.Int32
	ch := make(chan imageData)
	var wg sync.WaitGroup

	doc.Find("img").Each(func(i int, s *goquery.Selection) {
		src, exists := s.Attr("src")
		if !exists {
			fmt.Println("Не корректный путь:", src)
			return
		}

		//fmt.Println("Add", src)

		parsedURL, err := url.Parse(src)
		if err != nil {
			log.Fatal(err)
		}

		go func() {
			wg.Add(1)

			ch <- imageData{
				source: src,
				path:   folderName + "/" + path.Base(parsedURL.Path),
			}
		}()
	})

	limitRoutines := max(runtime.NumCPU(), 4)

	for range limitRoutines {
		go func() {
			for image := range ch {
				downloaded.Add(1)
				fmt.Println("Downloading", image.source)

				if err := downloadFile(image); err != nil {
					log.Println(err)

					downloaded.Add(-1)
					continue
				}

				wg.Done()
			}
		}()
	}

	wg.Wait()
	close(ch)

	fmt.Println("Скачено:", downloaded.Load())
	fmt.Println("Чтобы выйти нажмите снова \"ввод\" (enter) ")
	var input string
	fmt.Scanln(&input)
}

func downloadFile(image imageData) error {
	resp, err := http.Get(image.source)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ошибка скачивания: %s", resp.Status)
	}

	file, err := os.Create(image.path)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = io.Copy(file, resp.Body)
	return err
}
