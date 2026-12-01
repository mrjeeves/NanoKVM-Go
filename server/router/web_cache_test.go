package router

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/contrib/static"
	"github.com/gin-gonic/gin"
)

func TestWebCacheControlServesCurrentFilesAfterUpgrade(t *testing.T) {
	webDir := t.TempDir()
	modified := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	writeFile := func(t *testing.T, name, content string) {
		t.Helper()
		path := filepath.Join(webDir, name)
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, modified, modified); err != nil {
			t.Fatal(err)
		}
	}

	r := gin.New()
	r.Use(webCacheControl())
	r.Use(static.Serve("/", static.LocalFile(webDir, true)))
	for _, file := range []struct{ url, name string }{
		{"/", "index.html"},
		{"/manifest.webmanifest", "manifest.webmanifest"},
		{"/cec-kvm.ico", "cec-kvm.ico"},
	} {
		t.Run(file.name, func(t *testing.T) {
			writeFile(t, file.name, "previous release")
			previous := httptest.NewRecorder()
			r.ServeHTTP(previous, httptest.NewRequest(http.MethodGet, file.url, nil))
			if previous.Code != http.StatusOK || previous.Body.String() != "previous release" {
				t.Fatalf("previous response = %d, %q", previous.Code, previous.Body.String())
			}

			writeFile(t, file.name, "current release")
			for _, validator := range []struct{ header, value string }{
				{"If-Modified-Since", modified.Format(http.TimeFormat)},
				{"If-None-Match", "*"},
			} {
				request := httptest.NewRequest(http.MethodGet, file.url, nil)
				request.Header.Set(validator.header, validator.value)
				response := httptest.NewRecorder()
				r.ServeHTTP(response, request)
				if response.Code != http.StatusOK || response.Body.String() != "current release" {
					t.Fatalf("%s response = %d, %q", validator.header, response.Code, response.Body.String())
				}
				if cache := response.Header().Get("Cache-Control"); cache != "no-store" {
					t.Fatalf("Cache-Control = %q, want no-store", cache)
				}
			}
		})
	}

	if err := os.Mkdir(filepath.Join(webDir, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, "assets/index-abc123.js", "build asset")
	response := httptest.NewRecorder()
	r.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/assets/index-abc123.js", nil))
	if response.Code != http.StatusOK || !strings.Contains(response.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("build asset response = %d, Cache-Control = %q", response.Code, response.Header().Get("Cache-Control"))
	}
}
