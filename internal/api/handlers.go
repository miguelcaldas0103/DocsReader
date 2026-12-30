package api

import (
	"fmt"
	"log"
	"net/http"
)

func Health(w http.ResponseWriter, r *http.Request) {
	_, err := fmt.Fprint(w, "API is responsive.")
	if err != nil {
		log.Fatal(err)
	}
}
