package main

import (
	"fmt"
	"net/http"

	"golang.org/x/net/html"
	"golang.org/x/text/language"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		tag := language.English
		fmt.Fprintf(w, "Hello, %s!", tag)
	})

	// Parse HTML (just to use the import)
	_, _ = html.Parse(nil)
}
