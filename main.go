// Command go-web-app serves Hasin Ullah's personal DevOps portfolio.
package main

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// The static directory is compiled into the binary, so the server works
// from any working directory (for example inside a container).
//
//go:embed static
var staticFiles embed.FS

const (
	defaultPort  = "8080"
	notFoundPage = "404.html"
)

// pageFiles maps each public route to its HTML file in static/.
var pageFiles = map[string]string{
	"/":         "index.html",
	"/about":    "about.html",
	"/projects": "projects.html",
	"/contact":  "contact.html",
}

// legacyRedirects keeps the old routes working.
var legacyRedirects = map[string]string{
	"/home":    "/",
	"/courses": "/projects",
}

var assetPrefixes = []string{"/css/", "/js/", "/images/"}

type site struct {
	content  fs.FS
	pages    map[string][]byte
	notFound []byte
	assets   http.Handler
}

func newSite(content fs.FS) (*site, error) {
	s := &site{
		content: content,
		pages:   make(map[string][]byte, len(pageFiles)),
		assets:  http.FileServerFS(content),
	}
	for route, name := range pageFiles {
		data, err := fs.ReadFile(content, name)
		if err != nil {
			return nil, fmt.Errorf("load page %s: %w", name, err)
		}
		s.pages[route] = data
	}
	nf, err := fs.ReadFile(content, notFoundPage)
	if err != nil {
		return nil, fmt.Errorf("load page %s: %w", notFoundPage, err)
	}
	s.notFound = nf
	return s, nil
}

// newHandler builds the portfolio handler from the embedded static files.
func newHandler() (http.Handler, error) {
	sub, err := fs.Sub(staticFiles, "static")
	if err != nil {
		return nil, err
	}
	return newSite(sub)
}

func (s *site) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")

	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "405 method not allowed", http.StatusMethodNotAllowed)
		return
	}

	path := r.URL.Path
	if dest, ok := legacyRedirects[path]; ok {
		http.Redirect(w, r, dest, http.StatusMovedPermanently)
		return
	}
	if body, ok := s.pages[path]; ok {
		writeHTML(w, r, http.StatusOK, body)
		return
	}
	if s.isAsset(path) {
		w.Header().Set("Cache-Control", "public, max-age=3600")
		s.assets.ServeHTTP(w, r)
		return
	}
	writeHTML(w, r, http.StatusNotFound, s.notFound)
}

// isAsset reports whether path is an existing file under an asset directory.
// Directories are rejected so the file server never lists their contents.
func (s *site) isAsset(path string) bool {
	if strings.HasSuffix(path, "/") {
		return false
	}
	for _, prefix := range assetPrefixes {
		if strings.HasPrefix(path, prefix) {
			info, err := fs.Stat(s.content, strings.TrimPrefix(path, "/"))
			return err == nil && !info.IsDir()
		}
	}
	return false
}

func writeHTML(w http.ResponseWriter, r *http.Request, status int, body []byte) {
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Content-Length", strconv.Itoa(len(body)))
	h.Set("Cache-Control", "no-cache")
	w.WriteHeader(status)
	if r.Method != http.MethodHead {
		_, _ = w.Write(body)
	}
}

// listenAddr returns the address to listen on, using $PORT or 8080.
func listenAddr() string {
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}
	return ":" + port
}

func main() {
	handler, err := newHandler()
	if err != nil {
		log.Fatal(err)
	}
	srv := &http.Server{
		Addr:              listenAddr(),
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("portfolio listening on %s", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}
