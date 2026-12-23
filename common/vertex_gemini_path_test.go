package common

import (
	"strings"
	"testing"
)

func TestVertexGeminiPathMarker(t *testing.T) {
	if !IsVertexGeminiPath("/v1/projects/test-project/locations/us-central1/publishers/google/models/gemini-4-hydrogen:generateContent") {
		t.Fatal("Vertex resource marker not recognized")
	}
	for _, path := range []string{"/v1/models/gemini-4-hydrogen:generateContent", "/v1beta/models/gemini-4-hydrogen:generateContent", "/other/v1/projects/test-project"} {
		if IsVertexGeminiPath(path) {
			t.Fatalf("unrelated path recognized as Vertex: %q", path)
		}
	}
}

func TestVertexGeminiPathParser(t *testing.T) {
	prefix := "/v1/projects/test-project/locations/us-central1/publishers/google/models/"
	for _, action := range []string{"generateContent", "streamGenerateContent"} {
		t.Run(action, func(t *testing.T) {
			got, err := ParseVertexGeminiPath(prefix + "gemini-4-hydrogen:" + action)
			if err != nil || got.ResourcePrefix != prefix || got.Model != "gemini-4-hydrogen" || got.Action != action {
				t.Fatalf("parsed path=%#v, err=%v", got, err)
			}
		})
	}
	valid := prefix + "gemini-4-hydrogen:generateContent"
	for _, path := range []string{
		strings.Replace(valid, "/v1/", "/v1beta/", 1),
		strings.Replace(valid, "/google/", "/other/", 1),
		strings.Replace(valid, "test-project", "", 1),
		strings.Replace(valid, "us-central1", "", 1),
		strings.Replace(valid, "test-project", "..", 1),
		strings.Replace(valid, "test-project", "%74est-project", 1),
		strings.Replace(valid, "test-project", "test%2fproject", 1),
		strings.Replace(valid, "test-project", "test\\project", 1),
		strings.Replace(valid, "test-project", "test project", 1),
		strings.Replace(valid, "test-project", "测试", 1),
		strings.Replace(valid, "test-project", strings.Repeat("a", 129), 1),
		strings.Replace(valid, "us-central1", ".", 1),
		strings.Replace(valid, "gemini-4-hydrogen", "", 1),
		strings.Replace(valid, "gemini-4-hydrogen", "../gemini-4-hydrogen", 1),
		strings.Replace(valid, "gemini-4-hydrogen", "gemini%252f4", 1),
		strings.Replace(valid, "generateContent", "", 1),
		strings.Replace(valid, "generateContent", "embedContent", 1),
		strings.Replace(valid, "generateContent", "generateContentExtra", 1),
		valid + "/extra", valid + ":extra", valid + "?alt=sse",
	} {
		t.Run(path, func(t *testing.T) {
			if _, err := ParseVertexGeminiPath(path); err == nil {
				t.Fatal("invalid Vertex resource accepted")
			}
		})
	}
}
