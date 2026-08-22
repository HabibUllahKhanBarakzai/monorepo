package listingintake

import (
	"encoding/json"
	"testing"
)

func TestRequestBodyConstrainsRequestedFieldToCanonicalValues(t *testing.T) {
	condition := FieldDefinition{
		Key: "condition", Question: "What condition is the item in?", ValueType: ValueText,
		Required: true, AllowedValues: []string{"new_with_tags", "like_new", "good", "fair"},
	}
	extractor := NewOpenAIExtractor(OpenAIConfig{BaseURL: "http://localhost:11434/v1", Model: "qwen"})

	body, err := extractor.requestBody(ExtractionRequest{RequestedField: &condition})
	if err != nil {
		t.Fatal(err)
	}
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatal(err)
	}
	responseFormat := payload["response_format"].(map[string]any)
	if responseFormat["type"] != "json_schema" {
		t.Fatalf("response format = %v, want json_schema", responseFormat["type"])
	}
	jsonSchema := responseFormat["json_schema"].(map[string]any)
	schema := jsonSchema["schema"].(map[string]any)
	patches := schema["properties"].(map[string]any)["patches"].(map[string]any)
	patch := patches["items"].(map[string]any)
	properties := patch["properties"].(map[string]any)
	if properties["field"].(map[string]any)["const"] != "condition" {
		t.Fatalf("field schema = %#v", properties["field"])
	}
	values := properties["value"].(map[string]any)["enum"].([]any)
	if len(values) != 4 || values[2] != "good" {
		t.Fatalf("condition values = %#v", values)
	}
}

func TestRequestBodyAllowsDescriptionToPopulateOtherFields(t *testing.T) {
	description := FieldDefinition{Key: "description", ValueType: ValueText, Required: true}
	text := "It is a beautiful glittering green bridal dress, six months old"
	extractor := NewOpenAIExtractor(OpenAIConfig{BaseURL: "http://localhost:11434/v1", Model: "qwen"})

	body, err := extractor.requestBody(ExtractionRequest{SellerText: &text, RequestedField: &description})
	if err != nil {
		t.Fatal(err)
	}
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatal(err)
	}
	responseFormat := payload["response_format"].(map[string]any)
	if responseFormat["type"] != "json_object" {
		t.Fatalf("response format = %v, want broad JSON object extraction", responseFormat["type"])
	}
}
