package file_downloader

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
)

var targetMu sync.Mutex

func fileNameFromURL(u *url.URL) string {
	name := path.Base(u.Path)
	if strings.HasSuffix(u.Path, "/") || name == "." || name == "/" || name == "" {
		name = "image"
	}

	name = strings.TrimSpace(name)
	name = strings.Map(func(r rune) rune {
		switch r {
		case '<', '>', ':', '"', '/', '\\', '|', '?', '*':
			return '_'
		default:
			return r
		}
	}, name)

	if name == "" || name == "." || name == ".." {
		return "image"
	}

	return name
}

func saveResponse(dir, baseName string, body io.Reader, maxSize int64) (string, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("создание каталога %q: %w", dir, err)
	}

	temp, err := os.CreateTemp(dir, ".download-*")
	if err != nil {
		return "", fmt.Errorf("создание временного файла: %w", err)
	}
	tempName := temp.Name()
	defer os.Remove(tempName)
	defer temp.Close()

	size, err := io.Copy(temp, io.LimitReader(body, maxSize+1))
	if err != nil {
		return "", fmt.Errorf("запись файла: %w", err)
	}
	if size > maxSize {
		return "", fmt.Errorf("размер файла превышает лимит %s", formatSize(maxSize))
	}
	if err := temp.Close(); err != nil {
		return "", fmt.Errorf("закрытие временного файла: %w", err)
	}

	return commitTempFile(tempName, dir, baseName)
}

func commitTempFile(tempName, dir, baseName string) (string, error) {
	targetMu.Lock()
	defer targetMu.Unlock()

	targetPath, err := uniqueTargetPath(dir, baseName)
	if err != nil {
		return "", err
	}

	if err := os.Rename(tempName, targetPath); err != nil {
		return "", fmt.Errorf("переименование файла: %w", err)
	}

	return filepath.Base(targetPath), nil
}

func uniqueTargetPath(dir, baseName string) (string, error) {
	candidate := filepath.Join(dir, baseName)

	exists, err := pathExists(candidate)
	if err != nil {
		return "", err
	}
	if !exists {
		return candidate, nil
	}

	ext := filepath.Ext(baseName)
	stem := strings.TrimSuffix(baseName, ext)

	for i := 1; ; i++ {
		candidate = filepath.Join(dir, fmt.Sprintf("%s_%d%s", stem, i, ext))

		exists, err = pathExists(candidate)
		if err != nil {
			return "", err
		}
		if !exists {
			return candidate, nil
		}
	}
}

func pathExists(filePath string) (bool, error) {
	if _, err := os.Stat(filePath); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}

		return false, fmt.Errorf("проверка файла %q: %w", filePath, err)
	}

	return true, nil
}
