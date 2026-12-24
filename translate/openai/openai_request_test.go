package openai

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/gorilla/schema"
	goopenai "github.com/sashabaranov/go-openai"
	"github.com/stretchr/testify/assert"
)

const okChatCompletionResponse = `{"id":"test","object":"chat.completion","created":1,"model":"gpt-4o","choices":[{"index":0,"message":{"role":"assistant","content":"你好"},"finish_reason":"stop"}]}`

func TestOpenAITranslateMaxCompletionTokens(t *testing.T) {
	for _, tt := range []struct {
		name        string
		maxTokens   int
		wantPresent bool
	}{
		{name: "unset omits max_completion_tokens", maxTokens: 0, wantPresent: false},
		{name: "explicit value is forwarded", maxTokens: 2048, wantPresent: true},
		{name: "explicit value above 4096 is not reset", maxTokens: 8192, wantPresent: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var body map[string]any
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				data, err := io.ReadAll(r.Body)
				assert.NoError(t, err)
				assert.NoError(t, json.Unmarshal(data, &body))
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(okChatCompletionResponse))
			}))
			defer server.Close()

			result, err := (&OpenAI{
				APIKey:              "test",
				APIUrl:              server.URL + "/v1",
				Model:               goopenai.GPT4o,
				MaxCompletionTokens: tt.maxTokens,
			}).Translate("Hello", "auto", "zh-CN")
			assert.NoError(t, err)
			assert.Equal(t, "你好", result)

			value, ok := body["max_completion_tokens"]
			assert.Equal(t, tt.wantPresent, ok)
			if tt.wantPresent {
				assert.Equal(t, float64(tt.maxTokens), value)
			}
		})
	}
}

func TestOpenAITranslateErrors(t *testing.T) {
	for _, tt := range []struct {
		name     string
		response string
	}{
		{
			name:     "empty choices",
			response: `{"id":"test","object":"chat.completion","choices":[]}`,
		},
		{
			name:     "truncated with empty content",
			response: `{"id":"test","object":"chat.completion","choices":[{"index":0,"message":{"role":"assistant","content":""},"finish_reason":"length"}]}`,
		},
		{
			name:     "truncated with partial content",
			response: `{"id":"test","object":"chat.completion","choices":[{"index":0,"message":{"role":"assistant","content":"你"},"finish_reason":"length"}]}`,
		},
		{
			name:     "empty content",
			response: `{"id":"test","object":"chat.completion","choices":[{"index":0,"message":{"role":"assistant","content":"  "},"finish_reason":"stop"}]}`,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(tt.response))
			}))
			defer server.Close()

			result, err := (&OpenAI{
				APIKey: "test",
				APIUrl: server.URL + "/v1",
				Model:  goopenai.GPT4o,
			}).Translate("Hello", "auto", "zh-CN")
			assert.Error(t, err)
			assert.Empty(t, result)
		})
	}
}

func TestOpenAIMaxCompletionTokensQueryBinding(t *testing.T) {
	decoder := schema.NewDecoder()
	decoder.SetAliasTag("json")
	decoder.IgnoreUnknownKeys(true)

	v := &OpenAI{}
	err := decoder.Decode(v, url.Values{
		"openai-api-key":               {"key"},
		"openai-api-url":               {"https://example.com/v1"},
		"openai-model":                 {"gpt-4o"},
		"openai-prompt":                {"prompt"},
		"openai-max-completion-tokens": {"8192"},
	})
	assert.NoError(t, err)
	assert.Equal(t, 8192, v.MaxCompletionTokens)
	assert.Equal(t, "gpt-4o", v.Model)
}
