package main

import (
	"log"
	"net/http"

	"github.com/miguelcaldas0103/docsreader/internal/api"
)

func main() {
	log.Println("Server initialized.")
	http.HandleFunc("/health", api.Health)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
