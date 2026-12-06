package handler

import "errors"

var (
	ErrInvalidImage           = errors.New("invalid image data")
	ErrUnsupportedImageFormat = errors.New("unsupported image format")
)
