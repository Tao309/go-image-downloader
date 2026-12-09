package file_downloader

import (
	"fmt"
	"time"
)

func FolderPath() string {
	return "images-" + time.Now().Format("2006-01-02")
}

func formatSize(size int64) string {
	if size < 0 {
		return "?"
	}

	switch {
	case size >= 1024*1024:
		return fmt.Sprintf("%.2f MB", float64(size)/(1024*1024))
	case size >= 1024:
		return fmt.Sprintf("%.2f KB", float64(size)/1024)
	default:
		return fmt.Sprintf("%d B", size)
	}
}
