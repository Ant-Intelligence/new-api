package router

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/middleware"
	"github.com/gin-gonic/gin"
)

func TestVertexAccessLogRedactsQueryWithoutChangingRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	prefix := "/v1/projects/log-fixture/locations/us-central1/publishers/google/models/"
	cases := []struct {
		name, path, query string
		status            int
		redact            bool
	}{
		{"valid-auth-rejection", prefix + "gemini-4-hydrogen:generateContent", "key=sk-", http.StatusUnauthorized, true},
		{"stream-auth-rejection", prefix + "gemini-4-hydrogen:streamGenerateContent", "key=sk-&alt=sse", http.StatusUnauthorized, true},
		{"encoded-model", prefix + "%67emini-4-hydrogen:generateContent", "key=fixture-query-value&alt=sse", http.StatusBadRequest, true},
		{"encoded-projects", strings.Replace(prefix, "/projects/", "/%70rojects/", 1) + "gemini-4-hydrogen:generateContent", "key=fixture-query-value", http.StatusBadRequest, true},
		{"extra-segment", prefix + "gemini-4-hydrogen:generateContent/extra", "key=fixture-query-value", http.StatusBadRequest, true},
		{"wrong-publisher", strings.Replace(prefix, "/google/", "/other/", 1) + "gemini-4-hydrogen:generateContent", "key=fixture-query-value", http.StatusNotFound, true},
		{"ordinary-v1beta-unchanged", "/v1beta/unregistered-fixture", "key=fixture-query-value&alt=sse", http.StatusNotFound, false},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			oldWriter := gin.DefaultWriter
			gin.DefaultWriter = &logs
			defer func() { gin.DefaultWriter = oldWriter }()
			r := gin.New()
			r.Use(func(c *gin.Context) { c.Set(common.RequestIdKey, "log-fixture"); c.Next() })
			middleware.SetUpLogger(r)
			SetRelayRouter(r)
			req := httptest.NewRequest(http.MethodPost, tt.path+"?"+tt.query, strings.NewReader(`{"contents":[]}`))
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != tt.status || req.URL.RawQuery != tt.query {
				t.Fatalf("logging changed route/query behavior: status=%d expected=%d", w.Code, tt.status)
			}
			if logs.Len() == 0 {
				t.Fatal("real Gin access logger produced no output")
			}
			if tt.redact && (strings.Contains(logs.String(), "key=") || strings.Contains(logs.String(), "fixture-query-value") || strings.Contains(logs.String(), "alt=sse")) {
				t.Fatal("Vertex access log retained a query component")
			}
			if !tt.redact && !strings.Contains(logs.String(), tt.query) {
				t.Fatal("ordinary v1beta logging behavior changed")
			}
		})
	}
}
