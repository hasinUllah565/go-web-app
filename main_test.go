package main

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func newTestHandler(t *testing.T) http.Handler {
	t.Helper()
	h, err := newHandler()
	if err != nil {
		t.Fatalf("newHandler: %v", err)
	}
	return h
}

func request(h http.Handler, method, path string) *httptest.ResponseRecorder {
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(method, path, nil))
	return rr
}

func TestPages(t *testing.T) {
	h := newTestHandler(t)
	tests := []struct{ path, want string }{
		{"/", "Hi, I’m Hasin Ullah Devops Engineer"},
		{"/about", "About Hasin Ullah"},
		{"/projects", "Enterprise DevSecOps CI/CD Pipeline"},
		{"/contact", "github.com/hasinUllah565"},
	}
	for _, tc := range tests {
		rr := request(h, http.MethodGet, tc.path)
		if rr.Code != http.StatusOK {
			t.Errorf("GET %s: status %d, want 200", tc.path, rr.Code)
		}
		if ct := rr.Header().Get("Content-Type"); ct != "text/html; charset=utf-8" {
			t.Errorf("GET %s: content type %q", tc.path, ct)
		}
		if !strings.Contains(rr.Body.String(), tc.want) {
			t.Errorf("GET %s: body missing %q", tc.path, tc.want)
		}
	}
}

func TestAssets(t *testing.T) {
	h := newTestHandler(t)
	tests := []struct{ path, contentType string }{
		{"/css/style.css", "text/css"},
		{"/js/script.js", "text/javascript"},
		{"/images/favicon.svg", "image/svg+xml"},
		{"/images/icons.svg", "image/svg+xml"},
	}
	for _, tc := range tests {
		rr := request(h, http.MethodGet, tc.path)
		if rr.Code != http.StatusOK {
			t.Errorf("GET %s: status %d, want 200", tc.path, rr.Code)
			continue
		}
		if ct := rr.Header().Get("Content-Type"); !strings.HasPrefix(ct, tc.contentType) {
			t.Errorf("GET %s: content type %q, want prefix %q", tc.path, ct, tc.contentType)
		}
		if rr.Body.Len() == 0 {
			t.Errorf("GET %s: empty body", tc.path)
		}
	}
}

func TestNotFound(t *testing.T) {
	h := newTestHandler(t)
	paths := []string{
		"/nope", "/home.html", "/index.html", "/static/css/style.css",
		"/css/", "/css/missing.css", "/images/", "/images/projects/", "/css/../index.html",
	}
	for _, p := range paths {
		rr := request(h, http.MethodGet, p)
		if rr.Code != http.StatusNotFound {
			t.Errorf("GET %s: status %d, want 404", p, rr.Code)
		}
		if ct := rr.Header().Get("Content-Type"); ct != "text/html; charset=utf-8" {
			t.Errorf("GET %s: content type %q", p, ct)
		}
	}
}

func TestLegacyRedirects(t *testing.T) {
	h := newTestHandler(t)
	for from, to := range legacyRedirects {
		rr := request(h, http.MethodGet, from)
		if rr.Code != http.StatusMovedPermanently {
			t.Errorf("GET %s: status %d, want 301", from, rr.Code)
		}
		if loc := rr.Header().Get("Location"); loc != to {
			t.Errorf("GET %s: Location %q, want %q", from, loc, to)
		}
	}
}

func TestMethods(t *testing.T) {
	h := newTestHandler(t)

	rr := request(h, http.MethodPost, "/")
	if rr.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST /: status %d, want 405", rr.Code)
	}
	if allow := rr.Header().Get("Allow"); allow != "GET, HEAD" {
		t.Errorf("POST /: Allow %q", allow)
	}

	rr = request(h, http.MethodHead, "/about")
	if rr.Code != http.StatusOK || rr.Body.Len() != 0 {
		t.Errorf("HEAD /about: status %d, body length %d", rr.Code, rr.Body.Len())
	}
}

// Every internal link and asset reference must resolve, and nothing from the
// previous site owner may remain in any page or asset.
func TestLinksAndContent(t *testing.T) {
	h := newTestHandler(t)
	ref := regexp.MustCompile(`(?:href|src)="(/[^"]*)"`)
	old := []string{"abhishek", "veeramalla", "iam-veeramalla", "argo cd operator"}

	targets := []string{"/css/style.css", "/js/script.js", "/images/icons.svg", "/images/favicon.svg", "/definitely-missing"}
	for route := range pageFiles {
		targets = append(targets, route)
	}

	for _, p := range targets {
		body := request(h, http.MethodGet, p).Body.String()
		lower := strings.ToLower(body)
		for _, word := range old {
			if strings.Contains(lower, word) {
				t.Errorf("%s still contains %q", p, word)
			}
		}
		if _, isPage := pageFiles[p]; !isPage {
			continue
		}
		for _, m := range ref.FindAllStringSubmatch(body, -1) {
			link := m[1]
			if i := strings.Index(link, "#"); i >= 0 {
				link = link[:i]
			}
			if link == "" {
				continue
			}
			if rr := request(h, http.MethodGet, link); rr.Code != http.StatusOK {
				t.Errorf("%s links to %s: status %d", p, m[1], rr.Code)
			}
		}
	}
}

func TestListenAddr(t *testing.T) {
	t.Setenv("PORT", "")
	if got := listenAddr(); got != ":8080" {
		t.Errorf("default listenAddr = %q, want :8080", got)
	}
	t.Setenv("PORT", "9090")
	if got := listenAddr(); got != ":9090" {
		t.Errorf("listenAddr = %q, want :9090", got)
	}
}
