package main

import (
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path"
	"strings"
	"time"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == "healthcheck" {
		if err := checkHomepage(); err != nil {
			log.Fatal(err)
		}
		return
	}

	site := os.DirFS("public")
	if _, err := fs.Stat(site, "index.html"); err != nil {
		log.Fatal(err)
	}
	files := http.FileServerFS(site)
	server := &http.Server{
		Addr:              ":8080",
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Only serve directories that Hugo generated a page for.
			name := path.Clean("." + r.URL.Path)
			if info, err := fs.Stat(site, name); err == nil && info.IsDir() {
				if _, err := fs.Stat(site, path.Join(name, "index.html")); err != nil {
					http.NotFound(w, r)
					return
				}
			}
			files.ServeHTTP(w, r)
		}),
	}
	log.Print("Serving public/ on ", server.Addr)
	log.Fatal(server.ListenAndServe())
}

func checkHomepage() error {
	client := &http.Client{
		Timeout: 2 * time.Second,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	response, err := client.Get("http://127.0.0.1:8080/")
	if err != nil {
		return fmt.Errorf("request homepage: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("homepage returned HTTP %d", response.StatusCode)
	}
	if contentType := response.Header.Get("Content-Type"); !strings.HasPrefix(contentType, "text/html") {
		return fmt.Errorf("homepage returned unexpected Content-Type %q", contentType)
	}
	return nil
}
