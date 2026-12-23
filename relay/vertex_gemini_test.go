package relay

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
	relayconstant "github.com/QuantumNous/new-api/relay/constant"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
)

type vertexFixtureTransport func(*http.Request) (*http.Response, error)

func (f vertexFixtureTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestVertexGeminiNativeRawPassThrough(t *testing.T) {
	path := "/v1/projects/test-project/locations/us-central1/publishers/google/models/gemini-4-hydrogen:generateContent"
	raw := `{"contents":[{"parts":[{"text":"fixture"}]}],"generationConfig":{"thinkingConfig":{"thinkingLevel":"MINIMAL"}},"fixtureUnknown":{"keep":true}}`
	service.InitHttpClient()
	client := service.GetHttpClient()
	oldTransport := client.Transport
	t.Cleanup(func() { client.Transport = oldTransport })
	for _, passThrough := range []bool{false, true} {
		t.Run(map[bool]string{false: "converted", true: "raw"}[passThrough], func(t *testing.T) {
			var sentBody, sentURL, sentKey string
			client.Transport = vertexFixtureTransport(func(r *http.Request) (*http.Response, error) {
				body, err := io.ReadAll(r.Body)
				if err != nil {
					return nil, err
				}
				sentBody, sentURL, sentKey = string(body), r.URL.String(), r.Header.Get("x-goog-api-key")
				return &http.Response{StatusCode: http.StatusBadRequest, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(`{"error":{"message":"fixture rejection","code":400}}`)), Request: r}, nil
			})
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest(http.MethodPost, path, strings.NewReader(raw))
			c.Request.Header.Set("Content-Type", "application/json")
			c.Set("relay_mode", relayconstant.RelayModeGemini)
			common.SetContextKey(c, constant.ContextKeyOriginalModel, "gemini-4-hydrogen")
			common.SetContextKey(c, constant.ContextKeyChannelType, constant.ChannelTypeGemini)
			common.SetContextKey(c, constant.ContextKeyChannelBaseUrl, "https://pool.invalid")
			common.SetContextKey(c, constant.ContextKeyChannelKey, "pool-fixture-key")
			common.SetContextKey(c, constant.ContextKeyChannelSetting, dto.ChannelSettings{PassThroughBodyEnabled: passThrough})
			var req dto.GeminiChatRequest
			if err := common.UnmarshalBodyReusable(c, &req); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { common.CleanupBodyStorage(c) })
			info := relaycommon.GenRelayInfoGemini(c, &req)
			if err := GeminiHelper(c, info); err == nil {
				t.Fatal("fixture must exit before quota/database operations")
			}
			if sentURL != "https://pool.invalid"+path || sentKey != "pool-fixture-key" {
				t.Fatalf("native outbound request URL=%q, key match=%v", sentURL, sentKey == "pool-fixture-key")
			}
			if passThrough && sentBody != raw {
				t.Fatalf("raw payload was transformed: %q", sentBody)
			}
			if !passThrough && strings.Contains(sentBody, "fixtureUnknown") {
				t.Fatal("conversion control must drop unknown DTO field")
			}
		})
	}
}
