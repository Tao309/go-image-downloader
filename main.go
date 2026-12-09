package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	fileDownloader "github.com/Tao309/go-image-downloader/filedownloader"
	"github.com/Tao309/go-image-downloader/types"
	"github.com/Tao309/go-image-downloader/urlutils"
)

func main() {
	fmt.Println("============================================")
	fmt.Println("          IMAGE DOWNLOADER v1.01")
	fmt.Println("============================================")
	fmt.Println()
	fmt.Println("Программа позволяет скачивать изображения:")
	fmt.Println("  • По ссылке на веб-страницу")
	fmt.Println("  • По прямой ссылке на изображение")
	fmt.Println("  • Из HTML-кода с тегами <img>")
	fmt.Println()
	fmt.Println("Поддерживаемые форматы: JPG, JPEG, PNG, WEBP")
	fmt.Println("Максимальное количество скачиваемых изображений:", fileDownloader.DownloadFilesLimit)
	fmt.Println()
	fmt.Println("Сохранение файлов:")
	fmt.Println("  • Изображения сохранятся в папку images-YYYY-MM-DD")
	fmt.Println("  • Папка создаётся автоматически в текущей директории")
	fmt.Println("  • Например:", fileDownloader.FolderPath())
	fmt.Println()
	fmt.Println("Вставьте URL или HTML-код и нажмите Enter.")
	fmt.Println("Для завершения ввода нажмите Enter на пустой строке.")
	fmt.Println("--------------------------------------------")
	fmt.Print("> ")

	var toEnd bool
	scanner := bufio.NewScanner(os.Stdin)

	for {
		var html strings.Builder

		for scanner.Scan() {
			line := scanner.Text()

			if strings.TrimSpace(line) == "" {
				toEnd = true
				break
			}

			html.WriteString(line)
			break
		}

		content := html.String()

		if content == "" {
			if toEnd {
				break
			}
			continue
		}

		fileDownloader.Downloaded.Store(0)
		fileDownloader.Failed.Store(0)

		var err error

		switch {
		case urlutils.IsWebsiteUrl(content):
			fmt.Println("> Скачиваем по ссылке веб-страницы")
			err = fileDownloader.DownloadImagesByWebsiteUrl(content)
			if err != nil {
				fmt.Println("Ошибка при скачивании файлов по HTML веб-страницы: ", err)
			}
		case urlutils.IsImageUrl(content):
			fmt.Println("> Скачиваем по ссылке изображения")
			err = fileDownloader.DownloadFile(types.ImageSource(content))
			if err != nil {
				fmt.Println("Ошибка при скачивании по ссылке картинки:", err)
			}
		default:
			fmt.Println("> Скачиваем по HTML-коду")
			err = fileDownloader.DownloadImages(content, "")

			if err != nil {
				fmt.Println("Ошибка скачивания по HTML-коду:", err)
			}
		}

		fmt.Println("Успешно скачано:", fileDownloader.Downloaded.Load())

		if failed := fileDownloader.Failed.Load(); failed > 0 {
			fmt.Println("Ошибок загрузки:", failed)
		}

		fmt.Println("Вставьте URL или HTML-код и нажмите Enter, или просто Enter на пустой строке для завершения")
		toEnd = true
	}
}
