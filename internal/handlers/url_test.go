package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestShortendUrlRejectsInvalidRequestBody(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name string
		body string
	}{
		{name: "missing url", body: `{"user_id":"user-123"}`},
		{name: "empty url", body: `{"url":""}`},
		{name: "invalid url", body: `{"url":"not-a-url"}`},
		{name: "malformed json", body: `{"url":`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := gin.New()
			router.Use(func(ctx *gin.Context) {
				ctx.Set("user_id", "user-123")
				ctx.Next()
			})
			router.POST("/shorten-url", ShortendUrl())

			request := httptest.NewRequest(http.MethodPost, "/shorten-url", strings.NewReader(tt.body))
			request.Header.Set("Content-Type", "application/json")
			recorder := httptest.NewRecorder()

			router.ServeHTTP(recorder, request)

			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("expected status %d, got %d: %s", http.StatusBadRequest, recorder.Code, recorder.Body.String())
			}

			var response map[string]any
			if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
				t.Fatalf("expected one valid JSON error response, got %q: %v", recorder.Body.String(), err)
			}
			if response["error"] != `Invalid request body; provide a valid URL in the "url" field` {
				t.Fatalf("unexpected error message: %v", response["error"])
			}
			if response["details"] == "" {
				t.Fatal("expected validation details in the error response")
			}
		})
	}
}
