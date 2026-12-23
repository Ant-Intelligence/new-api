package dto

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGeneralOpenAIRequestPreservesMessageToolFields(t *testing.T) {
	input := []byte(`{
		"model": "kimi-k3",
		"tools": [{"type": "function", "function": {"name": "weather"}}],
		"messages": [
			{
				"role": "system",
				"content": "system content",
				"tools": [{"type": "function", "function": {"name": "weather"}}]
			},
			{
				"role": "assistant",
				"content": null,
				"tool_calls": [{"id": "call_abc123", "type": "function", "function": {"name": "weather", "arguments": "{}"}}]
			},
			{
				"role": "tool",
				"tool_call_id": "call_abc123",
				"content": "{\"weather\":\"sunny\"}"
			}
		]
	}`)

	var request GeneralOpenAIRequest
	require.NoError(t, json.Unmarshal(input, &request))

	output, err := json.Marshal(request)
	require.NoError(t, err)

	var got struct {
		Tools    json.RawMessage `json:"tools"`
		Messages []Message       `json:"messages"`
	}
	require.NoError(t, json.Unmarshal(output, &got))
	require.JSONEq(t, `[{"type":"function","function":{"name":"weather"}}]`, string(got.Tools))
	require.Len(t, got.Messages, 3)
	require.JSONEq(t, `[{"type":"function","function":{"name":"weather"}}]`, string(got.Messages[0].Tools))
	require.JSONEq(t, `[{"id":"call_abc123","type":"function","function":{"name":"weather","arguments":"{}"}}]`, string(got.Messages[1].ToolCalls))
	require.Equal(t, "call_abc123", got.Messages[2].ToolCallId)
}
