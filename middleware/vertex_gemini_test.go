package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	relayconstant "github.com/QuantumNous/new-api/relay/constant"
	"github.com/gin-gonic/gin"
)

const vertexTestPrefix = "/v1/projects/test-project/locations/us-central1/publishers/google/models/"

func vertexTestContext(path string) (*gin.Context, *httptest.ResponseRecorder) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{"contents":[]}`))
	c.Request.Header.Set("Content-Type", "application/json")
	return c, w
}

func TestVertexGeminiModelRequest(t *testing.T) {
	for _, action := range []string{"generateContent", "streamGenerateContent"} {
		t.Run(action, func(t *testing.T) {
			c, _ := vertexTestContext(vertexTestPrefix + "gemini-4-hydrogen:" + action)
			req, selectChannel, err := getModelRequest(c)
			if err != nil || !selectChannel || req == nil || req.Model != "gemini-4-hydrogen" {
				t.Fatalf("model request = %#v, select=%v, err=%v", req, selectChannel, err)
			}
			if c.GetInt("relay_mode") != relayconstant.RelayModeGemini {
				t.Fatal("Vertex request must use native Gemini relay mode")
			}
			if got := extractModelNameFromGeminiPath(c.Request.URL.Path); got != "gemini-4-hydrogen" {
				t.Fatalf("model extraction = %q", got)
			}
		})
	}
	for _, project := range []string{"mj", "suno", "embed"} {
		t.Run(project, func(t *testing.T) {
			path := strings.Replace(vertexTestPrefix, "test-project", project, 1) + "gemini-4-hydrogen:generateContent"
			c, _ := vertexTestContext(path)
			req, _, err := getModelRequest(c)
			if err != nil || req == nil || req.Model != "gemini-4-hydrogen" || c.GetInt("relay_mode") != relayconstant.RelayModeGemini {
				t.Fatalf("resource names must not select another protocol: req=%#v, err=%v", req, err)
			}
		})
	}
}

func TestVertexGeminiRejectsInvalidPath(t *testing.T) {
	valid := vertexTestPrefix + "gemini-4-hydrogen:generateContent"
	paths := []string{
		strings.Replace(valid, "/google/", "/other/", 1),
		strings.Replace(valid, "/test-project/", "//", 1),
		strings.Replace(valid, "/us-central1/", "//", 1),
		strings.Replace(valid, "/test-project/", "/../", 1),
		strings.Replace(valid, "/test-project/", "/%74est-project/", 1),
		strings.Replace(valid, "/us-central1/", "/us%2fcentral1/", 1),
		strings.Replace(valid, ":generateContent", ":embedContent", 1),
		strings.Replace(valid, ":generateContent", ":generateContentExtra", 1),
		strings.Replace(valid, ":generateContent", "", 1),
		strings.Replace(valid, "gemini-4-hydrogen", "", 1),
		strings.Replace(valid, "gemini-4-hydrogen", "%67emini-4-hydrogen", 1),
		strings.Replace(valid, "gemini-4-hydrogen", "gemini%252f4", 1),
		valid + "/extra",
		valid + ":extra",
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			c, _ := vertexTestContext(path)
			if _, _, err := getModelRequest(c); err == nil {
				t.Fatal("invalid Vertex path accepted")
			}
			if model := extractModelNameFromGeminiPath(path); model != "" {
				t.Fatalf("invalid Vertex path yielded model %q", model)
			}
			c, w := vertexTestContext(path)
			TokenAuth()(c)
			if w.Code != http.StatusBadRequest {
				t.Fatalf("path must be rejected before token lookup, status=%d", w.Code)
			}
		})
	}
}

func TestVertexGeminiKeyRecognition(t *testing.T) {
	for _, source := range []string{"header", "query"} {
		t.Run(source, func(t *testing.T) {
			path := vertexTestPrefix + "gemini-4-hydrogen:generateContent"
			if source == "query" {
				path += "?key=sk-"
			}
			c, w := vertexTestContext(path)
			if source == "header" {
				c.Request.Header.Set("x-goog-api-key", "sk-")
			}
			TokenAuth()(c)
			if got := c.Request.Header.Get("Authorization"); got != "Bearer sk-" {
				t.Fatalf("Gemini key not normalized, got %q", got)
			}
			if w.Code != http.StatusUnauthorized {
				t.Fatalf("empty synthetic token must still be rejected, status=%d", w.Code)
			}
		})
	}
}

func TestVertexGeminiOrdinaryPathRegression(t *testing.T) {
	for _, version := range []string{"v1", "v1beta"} {
		c, _ := vertexTestContext("/" + version + "/models/gemini-2.0-flash:generateContent")
		req, _, err := getModelRequest(c)
		if err != nil || req.Model != "gemini-2.0-flash" || c.GetInt("relay_mode") != relayconstant.RelayModeGemini {
			t.Fatalf("ordinary Gemini regression: req=%#v, err=%v", req, err)
		}
	}
}

func TestVertexGeminiBodyStoragePreservesUnknownFields(t *testing.T) {
	c, _ := vertexTestContext(vertexTestPrefix + "gemini-4-hydrogen:generateContent")
	raw := `{"contents":[{"parts":[{"text":"fixture"}]}],"generationConfig":{"thinkingConfig":{"thinkingLevel":"MINIMAL"}},"fixtureUnknown":{"keep":true}}`
	c.Request.Body = http.NoBody
	c.Set(common.KeyRequestBody, []byte(raw))
	if _, _, err := getModelRequest(c); err != nil {
		t.Fatal(err)
	}
	body, err := common.GetRequestBody(c)
	if err != nil || string(body) != raw {
		t.Fatalf("raw body changed: %q, err=%v", body, err)
	}
}
