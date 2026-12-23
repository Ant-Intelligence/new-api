package controller

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/dto"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/relay/helper"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/types"
	"github.com/gin-gonic/gin"
)

type vertexControllerTransport func(*http.Request) (*http.Response, error)

func (f vertexControllerTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestVertexGeminiResourceNameCannotSelectEmbeddingHandler(t *testing.T) {
	path := "/v1/projects/embed/locations/us-central1/publishers/google/models/gemini-4-hydrogen:generateContent"
	raw := `{"contents":[{"parts":[{"text":"fixture"}]}],"fixtureUnknown":{"keep":true}}`
	service.InitHttpClient()
	client := service.GetHttpClient()
	oldTransport := client.Transport
	t.Cleanup(func() { client.Transport = oldTransport })
	var sentURL, sentBody string
	client.Transport = vertexControllerTransport(func(r *http.Request) (*http.Response, error) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			return nil, err
		}
		sentURL, sentBody = r.URL.String(), string(body)
		return &http.Response{StatusCode: http.StatusBadRequest, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(`{"error":{"message":"fixture rejection","code":400}}`)), Request: r}, nil
	})
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, path, strings.NewReader(raw))
	c.Request.Header.Set("Content-Type", "application/json")
	common.SetContextKey(c, constant.ContextKeyOriginalModel, "gemini-4-hydrogen")
	common.SetContextKey(c, constant.ContextKeyChannelType, constant.ChannelTypeGemini)
	common.SetContextKey(c, constant.ContextKeyChannelBaseUrl, "https://pool.invalid")
	common.SetContextKey(c, constant.ContextKeyChannelKey, "pool-fixture-key")
	common.SetContextKey(c, constant.ContextKeyChannelSetting, dto.ChannelSettings{PassThroughBodyEnabled: true})
	request, err := helper.GetAndValidateRequest(c, types.RelayFormatGemini)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { common.CleanupBodyStorage(c) })
	if _, ok := request.(*dto.GeminiChatRequest); !ok {
		t.Fatalf("native request parsed as %T", request)
	}
	info := relaycommon.GenRelayInfoGemini(c, request)
	if err := geminiRelayHandler(c, info); err == nil {
		t.Fatal("fixture must stop before quota/database operations")
	}
	if sentURL != "https://pool.invalid"+path || sentBody != raw || info.IsGeminiBatchEmbedding {
		t.Fatalf("resource name selected embedding flow: url=%q, body=%q", sentURL, sentBody)
	}
}
