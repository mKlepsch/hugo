package main

import (
	"io/fs"
	"log"
	"net/http"
	"os"
	"path"
	"time"
)

func main() {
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
