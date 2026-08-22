package marketplacesearch

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const maxResponseBytes = 64 << 10

const instructions = `You interpret natural-language buyer searches for a Pakistani preloved-fashion marketplace.
Return exactly one JSON object matching the supplied schema.
- The buyer may write English, Urdu, or Roman Urdu.
- Use category_slug, city, and condition only from the accepted values in the request.
- Prices are whole Pakistani rupees. Convert 20k/hazar to 20000 and 2 lakh/lac to 200000.
- search_text is a short literal catalogue phrase such as "white bridal" or "embroidered kurta". Omit occasion, city, size, condition, and price words because those have structured fields.
- Never invent a preference. Use null when it was not requested or cannot be mapped.
- summary is one short, friendly sentence explaining what was understood.
- understood is always an empty array; the application rebuilds it from validated values.
- Return valid JSON with no markdown.`

type OpenAIConfig struct {
	BaseURL         string
	APIKey          string
	Model           string
	MaxConcurrency  int
	DisableThinking bool
	HTTPClient      *http.Client
}

type OpenAIInterpreter struct {
	endpoint        string
	apiKey          string
	model           string
	disableThinking bool
	client          *http.Client
	limit           chan struct{}
}

func NewOpenAIInterpreter(config OpenAIConfig) *OpenAIInterpreter {
	concurrency := config.MaxConcurrency
	if concurrency < 1 {
		concurrency = 1
	}
	client := config.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	return &OpenAIInterpreter{
		endpoint: strings.TrimRight(config.BaseURL, "/") + "/chat/completions",
		apiKey:   config.APIKey, model: config.Model, disableThinking: config.DisableThinking,
		client: client, limit: make(chan struct{}, concurrency),
	}
}

func (i *OpenAIInterpreter) Interpret(ctx context.Context, request InterpretationRequest) (Interpretation, error) {
	select {
	case i.limit <- struct{}{}:
		defer func() { <-i.limit }()
	case <-ctx.Done():
		return Interpretation{}, ctx.Err()
	}
	payload, err := i.requestBody(request)
	if err != nil {
		return Interpretation{}, fmt.Errorf("build buyer search request: %w", err)
	}
	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodPost, i.endpoint, bytes.NewReader(payload))
	if err != nil {
		return Interpretation{}, fmt.Errorf("build buyer search HTTP request: %w", err)
	}
	httpRequest.Header.Set("Content-Type", "application/json")
	if i.apiKey != "" {
		httpRequest.Header.Set("Authorization", "Bearer "+i.apiKey)
	}
	response, err := i.client.Do(httpRequest)
	if err != nil {
		return Interpretation{}, fmt.Errorf("call buyer search model: %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes+1))
	if err != nil {
		return Interpretation{}, fmt.Errorf("read buyer search model: %w", err)
	}
	if len(body) > maxResponseBytes || response.StatusCode < 200 || response.StatusCode >= 300 {
		return Interpretation{}, fmt.Errorf("%w: model HTTP %d", ErrModelResponse, response.StatusCode)
	}
	var envelope struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if json.Unmarshal(body, &envelope) != nil || len(envelope.Choices) == 0 {
		return Interpretation{}, fmt.Errorf("%w: malformed completion", ErrModelResponse)
	}
	decoder := json.NewDecoder(strings.NewReader(envelope.Choices[0].Message.Content))
	decoder.DisallowUnknownFields()
	var result Interpretation
	if err := decoder.Decode(&result); err != nil {
		return Interpretation{}, fmt.Errorf("%w: %v", ErrModelResponse, err)
	}
	return result, nil
}

func (i *OpenAIInterpreter) requestBody(request InterpretationRequest) ([]byte, error) {
	contextJSON, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}
	schema := interpretationSchema(request)
	payload := map[string]any{
		"model": i.model,
		"messages": []map[string]any{
			{"role": "system", "content": instructions},
			{"role": "user", "content": "Interpret this buyer request and accepted catalogue vocabulary:\n" + string(contextJSON)},
		},
		"response_format": map[string]any{"type": "json_schema", "json_schema": map[string]any{"name": "buyer_search", "strict": true, "schema": schema}},
		"stream":          false, "temperature": 0,
	}
	if i.disableThinking {
		payload["enable_thinking"] = false
	}
	return json.Marshal(payload)
}

func interpretationSchema(request InterpretationRequest) map[string]any {
	nullableString := map[string]any{"type": []string{"string", "null"}}
	nullableInteger := map[string]any{"type": []string{"integer", "null"}, "minimum": 1, "maximum": 10000000}
	return map[string]any{
		"type": "object", "additionalProperties": false,
		"properties": map[string]any{
			"query": map[string]any{"type": "string"}, "summary": map[string]any{"type": "string"},
			"search_text":   nullableString,
			"category_slug": map[string]any{"type": []string{"string", "null"}, "enum": appendAny(categorySlugs(request.Categories), nil)},
			"city":          map[string]any{"type": []string{"string", "null"}, "enum": appendAny(cityCodes(request.Cities), nil)},
			"condition":     map[string]any{"type": []string{"string", "null"}, "enum": appendAny(request.Conditions, nil)},
			"min_price_pkr": nullableInteger, "max_price_pkr": nullableInteger,
			"size": nullableString, "color": nullableString, "occasion": nullableString,
			"understood": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
		},
		"required": []string{"query", "summary", "search_text", "category_slug", "city", "condition", "min_price_pkr", "max_price_pkr", "size", "color", "occasion", "understood"},
	}
}

func appendAny(values []string, extra any) []any {
	result := make([]any, 0, len(values)+1)
	for _, value := range values {
		result = append(result, value)
	}
	return append(result, extra)
}
