package handler

import (
	"errors"
	"io"
	"net/http"
	"sync"
)

var mu sync.Mutex
var textContent = "Hello, world!"

func GetText(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(textContent))
}

func PutText(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	// 1 MiB limit
	const maxBytes = 1 << 20
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)

	// read body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			http.Error(w, "Request body too large", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}

	// update text content
	mu.Lock()
	textContent = string(body)
	mu.Unlock()

	w.WriteHeader(http.StatusOK)
}
