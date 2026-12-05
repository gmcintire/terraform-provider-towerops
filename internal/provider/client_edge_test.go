package provider

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

type errorReadCloser struct{}

func (errorReadCloser) Read([]byte) (int, error) { return 0, errors.New("read failed") }
func (errorReadCloser) Close() error             { return nil }

func TestClient_doRequestMarshalError(t *testing.T) {
	client := NewClient("token", "http://example.com")

	_, err := client.doRequest(http.MethodPost, "/api/v1/test", map[string]any{"bad": func() {}})
	if err == nil || !strings.Contains(err.Error(), "failed to marshal request body") {
		t.Fatalf("expected marshal error, got %v", err)
	}
}

func TestClient_doRequestInvalidURL(t *testing.T) {
	client := NewClient("token", "http://[::1")

	_, err := client.doRequest(http.MethodGet, "/api/v1/test", nil)
	if err == nil || !strings.Contains(err.Error(), "failed to create request") {
		t.Fatalf("expected request construction error, got %v", err)
	}
}

func TestClient_doRequestReadError(t *testing.T) {
	client := NewClient("token", "http://example.com")
	client.HTTPClient = &http.Client{Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       errorReadCloser{},
			Header:     make(http.Header),
		}, nil
	})}

	_, err := client.doRequest(http.MethodGet, "/api/v1/test", nil)
	if err == nil || !strings.Contains(err.Error(), "failed to read response body") {
		t.Fatalf("expected response read error, got %v", err)
	}
}

func TestParseAPIError_EmptyBodyUsesStatusText(t *testing.T) {
	apiErr := parseAPIError(http.StatusTeapot, nil)
	if apiErr.Message != http.StatusText(http.StatusTeapot) {
		t.Fatalf("expected status text, got %q", apiErr.Message)
	}
}

func TestIntegrationWithCredentialsMarshalJSON(t *testing.T) {
	t.Run("without clear fields", func(t *testing.T) {
		body, err := json.Marshal(integrationWithCredentials{Provider: "sonar"})
		if err != nil {
			t.Fatalf("marshal integration: %v", err)
		}
		if strings.Contains(string(body), `"api_key"`) {
			t.Fatalf("unexpected credential in body: %s", body)
		}
	})

	t.Run("clear fields become explicit nulls", func(t *testing.T) {
		body, err := json.Marshal(integrationWithCredentials{
			Provider: "sonar",
			Clear:    []string{"api_key", "webhook_token"},
		})
		if err != nil {
			t.Fatalf("marshal integration: %v", err)
		}

		var decoded map[string]any
		if err := json.Unmarshal(body, &decoded); err != nil {
			t.Fatalf("unmarshal body: %v", err)
		}
		for _, key := range []string{"api_key", "webhook_token"} {
			value, ok := decoded[key]
			if !ok || value != nil {
				t.Fatalf("expected %s to be explicit null in %s", key, body)
			}
		}
	})
}

var _ io.Reader = errorReadCloser{}

func TestClient_RemainingErrorPaths(t *testing.T) {
	t.Run("default base URL", func(t *testing.T) {
		client := NewClient("token", "")
		if client.BaseURL != defaultBaseURL {
			t.Fatalf("default base URL = %q", client.BaseURL)
		}
	})

	t.Run("decode error", func(t *testing.T) {
		if _, err := decodeData[Site]([]byte(`not json`)); err == nil {
			t.Fatalf("expected decode error")
		}
	})

	t.Run("request transport error", func(t *testing.T) {
		client := NewClient("token", "http://example.com")
		client.HTTPClient = &http.Client{Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
			return nil, errors.New("transport failed")
		})}
		if _, err := client.doRequest(http.MethodGet, "/api/v1/test", nil); err == nil || !strings.Contains(err.Error(), "request failed") {
			t.Fatalf("expected transport error, got %v", err)
		}
	})

	t.Run("api error fields sorted", func(t *testing.T) {
		err := (&APIError{
			StatusCode: 422,
			Code:       "validation_error",
			Message:    "invalid",
			Fields: map[string][]string{
				"z": {"last", "again"},
				"a": {"first"},
			},
		}).Error()
		want := "API error (422 validation_error): invalid (a: first; z: last, again)"
		if err != want {
			t.Fatalf("error rendering = %q, want %q", err, want)
		}
	})
}
