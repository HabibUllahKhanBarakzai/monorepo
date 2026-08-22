package listingintake

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const maxModelResponseBytes = 1 << 20

const extractionInstructions = `You extract marketplace listing fields from seller text and images.
Return one JSON object matching the supplied JSON schema. Follow these rules:
- Propose only keys present in field_definitions.
- Do not propose a field whose current status is confirmed.
- Use only information supported by the latest seller message or its images.
- Never invent a category, brand, condition, size, price, or location.
- Use evidence_source_position=0 for seller text and the supplied 1-based media position for images.
- Use image_observation for directly visible facts and explicit_text for seller-stated facts.
- If evidence is insufficient, omit the patch instead of guessing.
- Never emit placeholders such as unknown, unspecified, N/A, none, null, or zero for missing values.
- Negated text does not supply a value. "Not Gucci" means omit brand.
- Condition phrases such as "not very good", "not so good", "bad", or "poor" mean fair. Never extract good from a negated phrase.
- Do not ask follow-up questions. The application selects the next question.
- Prices use whole Pakistani rupees. Convert written scales and number words: Rs 12,500 becomes 12500, "2 million" becomes 2000000, and "do lakh" becomes 200000.
- Use an allowed_values entry exactly when a field provides allowed_values.
- A title is a concise buyer-facing product name, not a copy of the seller's sentence. Use 2 to 12 words and at most 80 characters. Include only explicitly supported identifying details such as brand, item type, color, material, or size. Never include selling language, price, condition, location, or a complete sentence. Example: "I want to sell my white bridal dress for 1.5 lac; it is in good shape" becomes "White bridal dress".
- When requested_field is present, the seller is answering that exact field. Return its patch whenever the answer explicitly supports one of its allowed values.
- The latest answer may also contain other listing details. Return every explicitly supported field, not only requested_field.
- The response must be valid JSON with no markdown.`

var extractionResponseSchema = map[string]any{
	"type":                 "object",
	"additionalProperties": false,
	"properties": map[string]any{
		"patches": map[string]any{
			"type": "array",
			"items": map[string]any{
				"type":                 "object",
				"additionalProperties": false,
				"properties": map[string]any{
					"field":                    map[string]any{"type": "string"},
					"value":                    map[string]any{},
					"evidence_kind":            map[string]any{"type": "string", "enum": []string{"explicit_text", "explicit_choice", "image_observation", "model_interpretation", "inferred"}},
					"evidence_source_position": map[string]any{"type": "integer", "minimum": 0},
					"evidence_excerpt":         map[string]any{"type": []string{"string", "null"}},
					"confidence":               map[string]any{"type": "string", "enum": []string{"high", "medium", "low"}},
				},
				"required": []string{"field", "value", "evidence_kind", "evidence_source_position", "evidence_excerpt", "confidence"},
			},
		},
	},
	"required": []string{"patches"},
}

type OpenAIConfig struct {
	BaseURL         string
	APIKey          string
	Model           string
	MaxConcurrency  int
	DisableThinking bool
	HTTPClient      *http.Client
}

type OpenAIExtractor struct {
	endpoint        string
	apiKey          string
	model           string
	disableThinking bool
	client          *http.Client
	limit           chan struct{}
}

func NewOpenAIExtractor(config OpenAIConfig) *OpenAIExtractor {
	concurrency := config.MaxConcurrency
	if concurrency < 1 {
		concurrency = 4
	}
	client := config.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	return &OpenAIExtractor{
		endpoint: strings.TrimRight(config.BaseURL, "/") + "/chat/completions",
		apiKey:   config.APIKey, model: config.Model,
		disableThinking: config.DisableThinking,
		client:          client, limit: make(chan struct{}, concurrency),
	}
}

func (e *OpenAIExtractor) Extract(ctx context.Context, request ExtractionRequest) (ExtractionResult, error) {
	select {
	case e.limit <- struct{}{}:
		defer func() { <-e.limit }()
	case <-ctx.Done():
		return ExtractionResult{}, ctx.Err()
	}

	payload, err := e.requestBody(request)
	if err != nil {
		return ExtractionResult{}, fmt.Errorf("build model request: %w", err)
	}
	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodPost, e.endpoint, bytes.NewReader(payload))
	if err != nil {
		return ExtractionResult{}, fmt.Errorf("build model HTTP request: %w", err)
	}
	httpRequest.Header.Set("Content-Type", "application/json")
	if e.apiKey != "" {
		httpRequest.Header.Set("Authorization", "Bearer "+e.apiKey)
	}

	response, err := e.client.Do(httpRequest)
	if err != nil {
		return ExtractionResult{}, fmt.Errorf("call listing model: %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(response.Body, maxModelResponseBytes+1))
	if err != nil {
		return ExtractionResult{}, fmt.Errorf("read listing model response: %w", err)
	}
	if len(body) > maxModelResponseBytes {
		return ExtractionResult{}, fmt.Errorf("%w: response exceeds %d bytes", ErrModelResponse, maxModelResponseBytes)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return ExtractionResult{}, fmt.Errorf("listing model returned HTTP %d", response.StatusCode)
	}

	var envelope struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil || len(envelope.Choices) == 0 {
		return ExtractionResult{}, fmt.Errorf("%w: malformed completion envelope", ErrModelResponse)
	}
	var result ExtractionResult
	if err := decodeStrictJSON([]byte(envelope.Choices[0].Message.Content), &result); err != nil {
		return ExtractionResult{}, fmt.Errorf("%w: %v", ErrModelResponse, err)
	}
	if result.Patches == nil {
		result.Patches = []ExtractedPatch{}
	}
	return result, nil
}

func (e *OpenAIExtractor) requestBody(request ExtractionRequest) ([]byte, error) {
	responseSchema := extractionResponseSchema
	constrainToRequestedField := request.RequestedField != nil && !needsBroadExtraction(request)
	if constrainToRequestedField {
		responseSchema = requestedFieldResponseSchema(*request.RequestedField)
	}
	schema, err := json.Marshal(responseSchema)
	if err != nil {
		return nil, err
	}
	contextJSON, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}
	content := []map[string]any{{
		"type": "text",
		"text": "Extract listing patches from this JSON context:\n" + string(contextJSON),
	}}
	for _, medium := range request.Media {
		content = append(content, map[string]any{
			"type":      "image_url",
			"image_url": map[string]string{"url": medium.URL},
		})
	}
	messages := []map[string]any{
		{"role": "system", "content": extractionInstructions + "\nJSON schema:\n" + string(schema)},
		{"role": "user", "content": content},
	}
	responseFormat := map[string]any{"type": "json_object"}
	if constrainToRequestedField {
		responseFormat = map[string]any{
			"type": "json_schema",
			"json_schema": map[string]any{
				"name": "listing_extraction", "strict": true, "schema": responseSchema,
			},
		}
	}
	payload := map[string]any{
		"model":           e.model,
		"messages":        messages,
		"response_format": responseFormat,
		"stream":          false,
		"temperature":     0,
	}
	if e.disableThinking {
		payload["enable_thinking"] = false
	}
	return json.Marshal(payload)
}

func requestedFieldResponseSchema(definition FieldDefinition) map[string]any {
	value := map[string]any{}
	if len(definition.AllowedValues) > 0 {
		value = map[string]any{"type": "string", "enum": definition.AllowedValues}
	} else {
		switch definition.ValueType {
		case ValuePositiveInteger, ValueInteger:
			value = map[string]any{"type": "integer"}
		case ValueDecimal:
			value = map[string]any{"type": "number"}
		case ValueBoolean:
			value = map[string]any{"type": "boolean"}
		case ValueTextList:
			value = map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "minItems": 1}
		default:
			value = map[string]any{"type": "string"}
		}
	}
	patch := map[string]any{
		"type": "object", "additionalProperties": false,
		"properties": map[string]any{
			"field":                    map[string]any{"type": "string", "const": definition.Key},
			"value":                    value,
			"evidence_kind":            map[string]any{"type": "string", "enum": []string{"explicit_text", "explicit_choice", "image_observation", "model_interpretation"}},
			"evidence_source_position": map[string]any{"type": "integer", "minimum": 0},
			"evidence_excerpt":         map[string]any{"type": []string{"string", "null"}},
			"confidence":               map[string]any{"type": "string", "enum": []string{"high", "medium", "low"}},
		},
		"required": []string{"field", "value", "evidence_kind", "evidence_source_position", "evidence_excerpt", "confidence"},
	}
	return map[string]any{
		"type": "object", "additionalProperties": false,
		"properties": map[string]any{
			"patches": map[string]any{"type": "array", "items": patch, "maxItems": 1},
		},
		"required": []string{"patches"},
	}
}

func decodeStrictJSON(data []byte, destination any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	decoder.UseNumber()
	if err := decoder.Decode(destination); err != nil {
		return err
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return fmt.Errorf("multiple JSON values")
		}
		return err
	}
	return nil
}
