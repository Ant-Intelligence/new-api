package common

import (
	"errors"
	"strings"
)

// VertexGeminiPath is a pool relay resource, not an OAuth/IAM authorization claim.
// The request controls only these safe path segments; the administrator controls
// the channel base URL and key.
type VertexGeminiPath struct {
	ResourcePrefix string
	Model          string
	Action         string
}

func IsVertexGeminiPath(path string) bool {
	return strings.HasPrefix(path, "/v1/projects/")
}

// ParseVertexGeminiPath accepts only the unescaped canonical Google resource
// path. HTTP callers must pass URL.EscapedPath so percent-encoded aliases cannot
// bypass validation after net/http has decoded URL.Path.
func ParseVertexGeminiPath(path string) (VertexGeminiPath, error) {
	invalid := errors.New("invalid Vertex Gemini resource path")
	parts := strings.Split(path, "/")
	if len(parts) != 10 || parts[0] != "" || parts[1] != "v1" ||
		parts[2] != "projects" || parts[4] != "locations" ||
		parts[6] != "publishers" || parts[7] != "google" || parts[8] != "models" {
		return VertexGeminiPath{}, invalid
	}
	model, action, found := strings.Cut(parts[9], ":")
	if !found || (action != "generateContent" && action != "streamGenerateContent") ||
		!isSafeVertexSegment(parts[3]) || !isSafeVertexSegment(parts[5]) || !isSafeVertexSegment(model) {
		return VertexGeminiPath{}, invalid
	}
	return VertexGeminiPath{
		ResourcePrefix: strings.Join(parts[:9], "/") + "/",
		Model:          model,
		Action:         action,
	}, nil
}

func isSafeVertexSegment(segment string) bool {
	if segment == "" || len(segment) > 128 {
		return false
	}
	for i := 0; i < len(segment); i++ {
		c := segment[i]
		isAlphanumeric := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
		if !isAlphanumeric && (i == 0 || c != '-' && c != '_' && c != '.') {
			return false
		}
	}
	return true
}
