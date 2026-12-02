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
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Вставь HTML-код (Enter для завершения):")

	var html strings.Builder

	for scanner.Scan() {
		line := scanner.Text()

		html.WriteString(line)
		fmt.Println("Нажмите Enter ещё раз, чтобы начать скачивание")

		if line == "" {
			fmt.Println(">>> Начинаем скачивание")
			break
		}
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

	doc.Find("img").Each(func(i int, s *goquery.Selection) {
		src, exists := s.Attr("src")
		if exists {
			fmt.Println("Src:", src)
		}

		parsedURL, err := url.Parse(src)
		fileName := path.Base(parsedURL.Path)
		if err != nil {
			log.Fatal(err)
		}

		err = downloadFile(
			src,
			folderName+"/"+fileName,
		)

		if err != nil {
			log.Fatal(err)
		}
	})
}

func downloadFile(url string, filePath string) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ошибка скачивания: %s", resp.Status)
	}

	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = io.Copy(file, resp.Body)
	return err
}
