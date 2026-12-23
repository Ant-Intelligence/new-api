package router

import (
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestVertexGeminiRouteRegistration(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	SetRelayRouter(r)
	want := map[string]bool{
		"/v1/projects/:project/locations/:location/publishers/google/models/*path": false,
		"/v1/models/*path":     false,
		"/v1beta/models/*path": false,
	}
	for _, route := range r.Routes() {
		if route.Method == http.MethodPost {
			if _, ok := want[route.Path]; ok {
				want[route.Path] = true
			}
		}
	}
	for path, found := range want {
		if !found {
			t.Errorf("POST route not registered: %s", path)
		}
	}
}
