package gemini

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/dto"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	relayconstant "github.com/QuantumNous/new-api/relay/constant"
	"github.com/QuantumNous/new-api/setting/model_setting"
	"github.com/gin-gonic/gin"
)

const vertexURLPrefix = "/v1/projects/test-project/locations/us-central1/publishers/google/models/"

func TestVertexGeminiRequestURL(t *testing.T) {
	for _, action := range []string{"generateContent", "streamGenerateContent"} {
		t.Run(action, func(t *testing.T) {
			path := vertexURLPrefix + "gemini-4-hydrogen:" + action
			query := "?key=sk-"
			want := "https://pool.invalid/pool" + path
			if action == "streamGenerateContent" {
				query += "&alt=sse"
				want += "?alt=sse"
			}
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest(http.MethodPost, path+query, nil)
			c.Set("relay_mode", relayconstant.RelayModeGemini)
			common.SetContextKey(c, constant.ContextKeyOriginalModel, "gemini-4-hydrogen")
			info := relaycommon.GenRelayInfoGemini(c, &dto.GeminiChatRequest{})
			info.ChannelMeta = &relaycommon.ChannelMeta{ChannelBaseUrl: "https://pool.invalid/pool/", UpstreamModelName: "gemini-4-hydrogen"}
			got, err := (&Adaptor{}).GetRequestURL(info)
			if err != nil || got != want {
				t.Fatalf("URL=%q, want=%q, err=%v", got, want, err)
			}
			if action == "streamGenerateContent" && (!info.IsStream || !info.DisablePing) {
				t.Fatal("native Vertex streaming must disable custom ping")
			}
			if strings.Contains(got, "key=") || strings.Contains(got, "/v1beta/") {
				t.Fatal("client key or rewritten version leaked upstream")
			}
			if strings.Contains(info.RequestURLPath, "key=") {
				t.Fatal("client query credential retained in loggable relay request path")
			}
		})
	}
}

func TestVertexGeminiActionDeterminesStreaming(t *testing.T) {
	for _, tt := range []struct {
		action string
		query  string
		stream bool
	}{
		{"generateContent", "?alt=sse", false},
		{"streamGenerateContent", "", true},
	} {
		t.Run(tt.action, func(t *testing.T) {
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			path := vertexURLPrefix + "gemini-4-hydrogen:" + tt.action
			c.Request = httptest.NewRequest(http.MethodPost, path+tt.query, nil)
			info := relaycommon.GenRelayInfoGemini(c, &dto.GeminiChatRequest{})
			info.ChannelMeta = &relaycommon.ChannelMeta{ChannelBaseUrl: "https://pool.invalid", UpstreamModelName: "gemini-4-hydrogen"}
			want := "https://pool.invalid" + path
			if tt.stream {
				want += "?alt=sse"
			}
			got, err := (&Adaptor{}).GetRequestURL(info)
			if err != nil || got != want || info.IsStream != tt.stream {
				t.Fatalf("path action lost: url=%q, stream=%v, err=%v", got, info.IsStream, err)
			}
		})
	}
}

func TestVertexGeminiRejectsUnsafeOutboundModel(t *testing.T) {
	for _, model := range []string{"../gemini-4-hydrogen", "gemini%2f4", "gemini-4-hydrogen:generateContent/extra", ""} {
		info := &relaycommon.RelayInfo{VertexResourcePrefix: vertexURLPrefix, ChannelMeta: &relaycommon.ChannelMeta{ChannelBaseUrl: "https://pool.invalid", UpstreamModelName: model}}
		if _, err := (&Adaptor{}).GetRequestURL(info); err == nil {
			t.Fatalf("unsafe outbound model accepted: %q", model)
		}
	}
	info := &relaycommon.RelayInfo{RequestURLPath: vertexURLPrefix + "gemini-4-hydrogen:generateContent", ChannelMeta: &relaycommon.ChannelMeta{ChannelBaseUrl: "https://pool.invalid", UpstreamModelName: "gemini-4-hydrogen"}}
	if _, err := (&Adaptor{}).GetRequestURL(info); err == nil {
		t.Fatal("Vertex path without validated resource prefix must not rewrite to v1beta")
	}
}

func TestVertexGeminiOrdinaryRequestURLRegression(t *testing.T) {
	for _, version := range []string{"v1", "v1beta"} {
		for _, stream := range []bool{false, true} {
			info := &relaycommon.RelayInfo{RequestURLPath: "/" + version + "/models/gemini-2.0-flash:generateContent", RelayMode: relayconstant.RelayModeGemini, IsStream: stream, ChannelMeta: &relaycommon.ChannelMeta{ChannelBaseUrl: "https://pool.invalid", UpstreamModelName: "gemini-2.0-flash"}}
			action := "generateContent"
			if stream {
				action = "streamGenerateContent?alt=sse"
			}
			want := "https://pool.invalid/" + model_setting.GetGeminiVersionSetting(info.UpstreamModelName) + "/models/gemini-2.0-flash:" + action
			got, err := (&Adaptor{}).GetRequestURL(info)
			if err != nil || got != want {
				t.Fatalf("ordinary URL regression: %q != %q, err=%v", got, want, err)
			}
		}
	}
}

func TestVertexGeminiPoolHeader(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, vertexURLPrefix+"gemini-4-hydrogen:generateContent", nil)
	c.Request.Header.Set("x-goog-api-key", "sk-client-fixture")
	h := http.Header{}
	info := &relaycommon.RelayInfo{ChannelMeta: &relaycommon.ChannelMeta{ApiKey: "pool-fixture-key"}}
	if err := (&Adaptor{}).SetupRequestHeader(c, &h, info); err != nil {
		t.Fatal(err)
	}
	if h.Get("x-goog-api-key") != "pool-fixture-key" || h.Get("Authorization") != "" {
		t.Fatal("only configured pool key must authenticate the outbound Gemini request")
	}
}
