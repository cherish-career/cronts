package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestConsoleAssets(t *testing.T) {
	r := gin.New()
	registerConsole(r)
	for route, mime := range map[string]string{
		"/": "text/html", "/app.css": "text/css", "/app.js": "text/javascript", "/mark.svg": "image/svg+xml",
	} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, route, nil))
		if w.Code != 200 || !strings.HasPrefix(w.Header().Get("Content-Type"), mime) || w.Body.Len() == 0 {
			t.Errorf("unexpected console asset response for %s: %d %s", route, w.Code, w.Header().Get("Content-Type"))
		}
	}
}
