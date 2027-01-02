package api

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
)

func Health(w http.ResponseWriter, r *http.Request) {
	_, err := fmt.Fprint(w, "API is responsive.")
	if err != nil {
		log.Fatal(err)
	}
}

func ReadFile(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 10<<20)
	file, header, err := r.FormFile("document")
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			http.Error(w, "File too large", http.StatusRequestEntityTooLarge)
			return
		}
		log.Printf("FormFile: %v", err)
		http.Error(w, "invalid upload", http.StatusBadRequest)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "could not read file", http.StatusInternalServerError)
		return
	}
	fmt.Fprintf(w, "received %q (%d bytes)\n", header.Filename, len(data))
}
