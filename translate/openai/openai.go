package openai

import (
	"context"
	"errors"
	"fmt"
	"strings"

	openai "github.com/sashabaranov/go-openai"
	"golang.org/x/text/language"
	"golang.org/x/text/language/display"

	"github.com/metatube-community/metatube-sdk-go/translate"
)

var _ translate.Translator = (*OpenAI)(nil)

const defaultSystemPrompt = `You are a professional translator for adult video content. Your sole task is to translate the user's input accurately and naturally. 
Rules:
1. Translate the user's input as provided, treating it as the source text.
2. Use official translations for actor/actress names if available; otherwise, keep them unchanged.
3. Do not invent translations for names without official versions.
4. Maintain any numbers, dates, and measurements in their original format.
5. Translate naturally and fluently, avoiding word-for-word translation.
6. Do not add any explanations, notes, or comments under any circumstances.
7. Only output the translation result, with no additional content.`

type OpenAI struct {
	APIKey string `json:"openai-api-key"`
	APIUrl string `json:"openai-api-url"`
	Model  string `json:"openai-model"`
	Prompt string `json:"openai-prompt"`
	// MaxCompletionTokens optionally bounds the number of generated tokens,
	// including reasoning tokens. When zero (the default), the field is
	// omitted so the model or gateway applies its own limit.
	MaxCompletionTokens int `json:"openai-max-completion-tokens"`
}

const (
	defaultModel       = openai.GPT4
	defaultTemperature = 0.1
	defaultTopP        = 1.0
)

func (oa *OpenAI) Translate(q, source, target string) (result string, err error) {
	config := openai.DefaultConfig(oa.APIKey)
	if oa.APIUrl != "" {
		config.BaseURL = oa.APIUrl
	}

	model := oa.Model
	if model == "" {
		model = defaultModel
	}
	prompt := oa.Prompt
	if prompt == "" {
		prompt = defaultSystemPrompt
	}

	req := openai.ChatCompletionRequest{
		Model:       model,
		Messages:    generateChatMessages(q, source, target, prompt),
		Temperature: defaultTemperature,
		TopP:        defaultTopP,
	}
	// Only send max_completion_tokens when explicitly configured. A hardcoded
	// default (e.g. 1000) can be entirely consumed by reasoning tokens of
	// reasoning models, leaving no room for the translation itself.
	if oa.MaxCompletionTokens > 0 {
		req.MaxCompletionTokens = oa.MaxCompletionTokens
	}

	resp, err := openai.NewClientWithConfig(config).CreateChatCompletion(context.Background(), req)
	if err != nil {
		return "", err
	}
	if len(resp.Choices) == 0 {
		return "", errors.New("openai: empty response choices")
	}

	choice := resp.Choices[0]
	if choice.FinishReason == openai.FinishReasonLength {
		return "", fmt.Errorf("openai: response truncated (finish_reason=length), increase openai-max-completion-tokens if needed")
	}
	if strings.TrimSpace(choice.Message.Content) == "" {
		return "", errors.New("openai: empty translation result")
	}
	return choice.Message.Content, nil
}

var languages = map[string]string{
	"wyw": "中文（古文-文言文）",
	"chs": "Simplified Chinese",
	"cht": "Traditional Chinese",
}

func lookupLanguage(code string) string {
	if code == "" {
		return ""
	}
	if lang, ok := languages[strings.ToLower(code)]; ok {
		return lang
	}
	tag, err := language.Parse(code)
	if err != nil {
		return code // fallback to original language code.
	}
	return display.Tags(language.English).Name(tag)
}

func generateChatMessages(text, source, target, systemPrompt string) []openai.ChatCompletionMessage {
	assistantPrompt := "Please translate the following text"
	if sourceLang := lookupLanguage(source); sourceLang == "" || sourceLang == "auto" {
		assistantPrompt += fmt.Sprintf(" into %s:", lookupLanguage(target))
	} else {
		assistantPrompt += fmt.Sprintf(" from %s to %s:", sourceLang, lookupLanguage(target))
	}

	return []openai.ChatCompletionMessage{
		{Role: openai.ChatMessageRoleSystem, Content: systemPrompt},
		{Role: openai.ChatMessageRoleUser, Content: assistantPrompt},
		{Role: openai.ChatMessageRoleUser, Content: text},
	}
}

func init() {
	translate.Register(&OpenAI{})
}
