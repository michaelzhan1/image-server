package handler

import (
	"bytes"
	"fmt"
	"image"
	"sync"
)

const (
	ImgWidth  = 240
	ImgHeight = 240
)

type ImageStore struct {
	mu          sync.RWMutex
	data        []byte
	contentType string
}

func (s *ImageStore) IsEmpty() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.data == nil
}

func (s *ImageStore) Get() ([]byte, string) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.data, s.contentType
}

func (s *ImageStore) Put(data []byte) error {
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("%w: could not decode image", ErrInvalidImage)
	}

	if config.Width != ImgWidth || config.Height != ImgHeight {
		return fmt.Errorf("%w: image must be %d x %d", ErrInvalidImage, ImgWidth, ImgHeight)
	}

	contentType := "image/" + format
	if contentType != "image/jpeg" && contentType != "image/png" {
		return fmt.Errorf("%w: image must be jpeg or png", ErrUnsupportedImageFormat)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.data = data
	s.contentType = contentType
	return nil
}
