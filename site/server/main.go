package main

import (
	"log"
	"net/http"
)

func main() {
	// The image keeps the site at /site; nothing here reads the filesystem
	// besides that directory, so the container needs no writable root.
	log.Fatal(http.ListenAndServe(":8080", http.FileServer(http.Dir("/site"))))
}
