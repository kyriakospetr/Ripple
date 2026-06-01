// Package testutil provides shared helpers and fakes for tests.
package testutil

import (
	"Ripple/internal/middleware"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// NewHandlerTestRouter returns a Gin router with common handler test middleware.
func NewHandlerTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(middleware.ErrorHandler())
	return router
}

// PerformJSONRequest sends a JSON request to router and returns the recorder.
func PerformJSONRequest(t *testing.T, router http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()

	payload, err := json.Marshal(body)
	require.NoError(t, err)

	return PerformRequest(router, method, path, bytes.NewReader(payload))
}

// PerformRequest sends a request to router and returns the recorder.
func PerformRequest(router http.Handler, method, path string, body *bytes.Reader) *httptest.ResponseRecorder {
	var req *http.Request
	if body == nil {
		req = httptest.NewRequestWithContext(context.Background(), method, path, http.NoBody)
	} else {
		req = httptest.NewRequestWithContext(context.Background(), method, path, body)
		req.Header.Set("Content-Type", "application/json")
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

// ResponseCookie finds a named response cookie or fails the test.
func ResponseCookie(t *testing.T, rec *httptest.ResponseRecorder, name string) *http.Cookie {
	t.Helper()

	for _, cookie := range rec.Result().Cookies() {
		if cookie.Name == name {
			return cookie
		}
	}
	t.Fatalf("expected %s cookie", name)
	return nil
}
