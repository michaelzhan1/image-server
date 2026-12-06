package handler

import (
	"errors"
	"io"
	"net/http"
	"strconv"
)

func GetImage(store *ImageStore) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		data, contentType := store.Get()
		if data == nil {
			http.Error(w, "No image found", http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", contentType)
		w.Header().Set("Content-Length", strconv.Itoa(len(data)))
		w.Write(data)
	}
}

func PutImage(store *ImageStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 5 MiB limit
		const maxBytes = 5 << 20
		r.Body = http.MaxBytesReader(w, r.Body, maxBytes)

		data, err := io.ReadAll(r.Body)
		if err != nil {
			if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
				http.Error(w, "Request body too large", http.StatusRequestEntityTooLarge)
				return
			}
			http.Error(w, "Failed to read request body", http.StatusBadRequest)
			return
		}

		err = store.Put(data)
		if err != nil {
			switch {
			case errors.Is(err, ErrInvalidImage):
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			case errors.Is(err, ErrUnsupportedImageFormat):
				http.Error(w, err.Error(), http.StatusUnsupportedMediaType)
				return
			default:
				http.Error(w, "Failed to store image", http.StatusInternalServerError)
				return
			}
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
