package storage

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"pms-backend/internal/domain"
)

type LocalStorage struct {
	baseDir string
}

func NewLocalStorage(baseDir string) *LocalStorage {
	return &LocalStorage{baseDir: baseDir}
}

func (s *LocalStorage) Save(subDir, originalFilename, contentType string, r io.Reader, allowedExts []string) (domain.UploadedFile, error) {
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(originalFilename)), ".")
	if len(allowedExts) > 0 {
		allowed := false
		for _, a := range allowedExts {
			if strings.EqualFold(strings.TrimSpace(a), ext) {
				allowed = true
				break
			}
		}
		if !allowed {
			return domain.UploadedFile{}, domain.NewError(domain.ErrBadRequest, fmt.Sprintf("file extension .%s is not allowed", ext))
		}
	}

	destDir := filepath.Join(s.baseDir, subDir)
	_ = os.MkdirAll(destDir, 0o755)
	safeBase := strings.ReplaceAll(filepath.Base(originalFilename), " ", "_")
	filename := fmt.Sprintf("%d-%s", time.Now().UnixNano(), safeBase)
	fullPath := filepath.Join(destDir, filename)

	dst, err := os.Create(fullPath)
	if err != nil {
		return domain.UploadedFile{}, err
	}
	defer dst.Close()

	n, err := io.Copy(dst, r)
	if err != nil {
		return domain.UploadedFile{}, err
	}
	if contentType == "" {
		contentType = ext
	}
	return domain.UploadedFile{
		FileName:    filename,
		ContentType: contentType,
		Size:        n,
	}, nil
}

func (s *LocalStorage) Delete(subDir, filename string) {
	if filename == "" {
		return
	}
	_ = os.Remove(filepath.Join(s.baseDir, subDir, filepath.Base(filename)))
}
