package listingintake

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
)

func TestAcceptPatchesUsesDirectDescriptionAnswerWhenModelOmitsIt(t *testing.T) {
	messageID := uuid.New()
	text := "It is a shirt in good shape, a lovely shirt"
	fields := Fields{"title": fieldState("Adidas shirt")}
	patches := acceptPatches(descriptionRequest(messageID, text), fields, nil)

	if len(patches) != 1 || patches[0].Field != "description" {
		t.Fatalf("patches = %#v, want one description patch", patches)
	}
	if string(fields["description"].Value) != `"It is a shirt in good shape, a lovely shirt"` {
		t.Fatalf("description = %s", fields["description"].Value)
	}
	if patches[0].Evidence.SourceID != messageID || !patches[0].ReviewRequired {
		t.Fatalf("description evidence = %#v", patches[0])
	}
}

func TestDescriptionAnswerUsesModelToCaptureAdditionalDetails(t *testing.T) {
	description := FieldDefinition{Key: "description", ValueType: ValueText, Required: true}
	text := "It's a beautiful glittering green bridal dress, six months old"
	request := ExtractionRequest{SellerText: &text, RequestedField: &description}

	if directlyAnswersRequestedField(request) {
		t.Fatal("rich description bypassed model extraction")
	}
}

func TestAcceptPatchesDoesNotTreatMetaQuestionAsDescription(t *testing.T) {
	fields := Fields{"title": fieldState("Adidas shirt")}
	patches := acceptPatches(descriptionRequest(uuid.New(), "what else do you need"), fields, nil)

	if len(patches) != 0 {
		t.Fatalf("patches = %#v, want no description", patches)
	}
	if _, exists := fields["description"]; exists {
		t.Fatal("meta question was stored as a description")
	}
}

func TestAcceptPatchesCanonicalizesAllowedValuesAndRejectsUnsupportedInferences(t *testing.T) {
	text := "Lahore"
	request := ExtractionRequest{
		MessageID: uuid.New(), SellerText: &text,
		FieldDefinitions: []FieldDefinition{
			{Key: "city", ValueType: ValueText, Required: true, AllowedValues: []string{"lahore", "karachi"}},
			{Key: "condition", ValueType: ValueText, Required: true, AllowedValues: []string{"new_with_tags", "good"}},
		},
	}
	fields := Fields{}
	patches := acceptPatches(request, fields, []ExtractedPatch{
		{
			Field: "city", Value: json.RawMessage(`"Lahore"`), EvidenceKind: EvidenceExplicitText,
			EvidenceSourcePosition: 0, Confidence: ConfidenceHigh,
		},
		{
			Field: "condition", Value: json.RawMessage(`"new_with_tags"`), EvidenceKind: EvidenceInferred,
			EvidenceSourcePosition: 0, Confidence: ConfidenceMedium,
		},
	})

	if len(patches) != 1 || patches[0].Field != "city" || string(patches[0].Value) != `"lahore"` {
		t.Fatalf("patches = %#v, want canonical Lahore only", patches)
	}
	if string(fields["city"].Value) != `"lahore"` {
		t.Fatalf("stored city = %s, want canonical value", fields["city"].Value)
	}
	if _, exists := fields["condition"]; exists {
		t.Fatal("unsupported inferred condition was accepted")
	}
}

func TestAcceptPatchesUsesRequestedConditionWhenModelOmitsIt(t *testing.T) {
	text := "in quite good condition"
	condition := FieldDefinition{
		Key: "condition", Question: "What condition is the item in?", ValueType: ValueText,
		Required: true, AllowedValues: []string{"new_with_tags", "like_new", "good", "fair"},
	}
	request := ExtractionRequest{
		MessageID: uuid.New(), SellerText: &text,
		FieldDefinitions: []FieldDefinition{condition}, RequestedField: &condition,
	}
	fields := Fields{}

	patches := acceptPatches(request, fields, nil)

	if len(patches) != 1 || patches[0].Field != "condition" || string(patches[0].Value) != `"good"` {
		t.Fatalf("patches = %#v, want canonical good condition", patches)
	}
	if string(fields["condition"].Value) != `"good"` {
		t.Fatalf("stored condition = %s, want good", fields["condition"].Value)
	}
}

func TestAcceptPatchesCanonicalizesSpacedAllowedValue(t *testing.T) {
	text := "It's in like new condition."
	condition := FieldDefinition{
		Key: "condition", ValueType: ValueText, Required: true,
		AllowedValues: []string{"new_with_tags", "like_new", "good", "fair"},
	}
	request := ExtractionRequest{
		MessageID: uuid.New(), SellerText: &text,
		FieldDefinitions: []FieldDefinition{condition}, RequestedField: &condition,
	}
	fields := Fields{}

	patches := acceptPatches(request, fields, nil)

	if len(patches) != 1 || string(patches[0].Value) != `"like_new"` {
		t.Fatalf("patches = %#v, want canonical like_new condition", patches)
	}
}

func TestAcceptPatchesUsesShortRequestedMaterialWhenModelOmitsIt(t *testing.T) {
	text := "The fabric is lawn."
	material := FieldDefinition{Key: "material", ValueType: ValueText, Required: true}
	request := ExtractionRequest{
		MessageID: uuid.New(), SellerText: &text,
		FieldDefinitions: []FieldDefinition{material}, RequestedField: &material,
	}
	fields := Fields{}

	patches := acceptPatches(request, fields, nil)

	if len(patches) != 1 || string(patches[0].Value) != `"lawn"` {
		t.Fatalf("patches = %#v, want lawn material", patches)
	}
}

func TestAcceptPatchesMapsNegatedGoodToFair(t *testing.T) {
	text := "It is not good."
	condition := FieldDefinition{
		Key: "condition", ValueType: ValueText, Required: true,
		AllowedValues: []string{"new_with_tags", "like_new", "good", "fair"},
	}
	request := ExtractionRequest{
		MessageID: uuid.New(), SellerText: &text,
		FieldDefinitions: []FieldDefinition{condition}, RequestedField: &condition,
	}

	patches := acceptPatches(request, Fields{}, nil)
	if len(patches) != 1 || string(patches[0].Value) != `"fair"` {
		t.Fatalf("patches = %#v, want fair condition for negated good", patches)
	}
}

func TestAcceptPatchesMapsNotVeryGoodConditionToFair(t *testing.T) {
	text := "Not very good"
	condition := FieldDefinition{
		Key: "condition", ValueType: ValueText, Required: true,
		AllowedValues: []string{"new_with_tags", "like_new", "good", "fair"},
	}
	request := ExtractionRequest{
		MessageID: uuid.New(), SellerText: &text,
		FieldDefinitions: []FieldDefinition{condition}, RequestedField: &condition,
	}
	fields := Fields{}

	patches := acceptPatches(request, fields, []ExtractedPatch{{
		Field: "condition", Value: json.RawMessage(`"good"`), EvidenceKind: EvidenceExplicitChoice,
		EvidenceSourcePosition: 0, Confidence: ConfidenceHigh,
	}})

	if len(patches) != 1 || string(patches[0].Value) != `"fair"` {
		t.Fatalf("patches = %#v, want canonical fair condition", patches)
	}
	if string(fields["condition"].Value) != `"fair"` {
		t.Fatalf("stored condition = %s, want fair", fields["condition"].Value)
	}
}

func TestAllowedValueDoesNotIgnoreNegationSeparatedByAdverb(t *testing.T) {
	if condition, ok := allowedValueFromAnswer("not really very good", []string{"good"}); ok {
		t.Fatalf("condition = %q, want negated good rejected", condition)
	}
}

func TestAcceptPatchesSkipsRequestedFieldWhenSellerDoesNotKnow(t *testing.T) {
	text := "I don't know"
	material := FieldDefinition{Key: "material", ValueType: ValueText, Required: true}
	request := ExtractionRequest{
		MessageID: uuid.New(), SellerText: &text,
		FieldDefinitions: []FieldDefinition{material}, RequestedField: &material,
	}
	fields := Fields{}

	patches := acceptPatches(request, fields, nil)

	if len(patches) != 1 || patches[0].Field != "material" || string(patches[0].Value) != "null" {
		t.Fatalf("patches = %#v, want one skipped material patch", patches)
	}
	if !fields["material"].Skipped || nextQuestion(request.FieldDefinitions, fields) != nil {
		t.Fatalf("skipped material did not advance conversation: %#v", fields["material"])
	}
}

func TestValueMatchesRejectsEmptyTextList(t *testing.T) {
	definition := FieldDefinition{Key: "occasions", ValueType: ValueTextList}
	if valueMatches(definition, json.RawMessage(`[]`)) {
		t.Fatal("empty text list was accepted by intake")
	}
}

func TestAcceptPatchesRejectsSellerSentenceAsTitle(t *testing.T) {
	text := "I want to sell my bridal dress for 1.5 lac RS, it's white colour dress in good shape"
	request := ExtractionRequest{
		MessageID: uuid.New(), SellerText: &text,
		FieldDefinitions: []FieldDefinition{{Key: "title", ValueType: ValueText, Required: true}},
	}
	fields := Fields{}
	patches := acceptPatches(request, fields, []ExtractedPatch{{
		Field: "title", Value: json.RawMessage(`"I want to sell my bridal dress for 1.5 lac RS, it's white colour dress in good shape"`),
		EvidenceKind: EvidenceExplicitText, EvidenceSourcePosition: 0, Confidence: ConfidenceHigh,
	}})

	if len(patches) != 0 {
		t.Fatalf("patches = %#v, want seller sentence rejected as title", patches)
	}
	if _, exists := fields["title"]; exists {
		t.Fatal("seller sentence was stored as title")
	}
}

func TestValidListingTitleAcceptsConciseBuyerFacingNames(t *testing.T) {
	for _, title := range []string{"White bridal dress", "Sana Safinaz bridal dress", "iPhone 15 Pro Max"} {
		if !validListingTitle(title) {
			t.Errorf("validListingTitle(%q) = false, want true", title)
		}
	}
}

func TestPricePKRFromAnswerReadsPakistaniPricePhrases(t *testing.T) {
	tests := map[string]int64{
		"2 million":               2_000_000,
		"two million rupees":      2_000_000,
		"1.5 lakh":                150_000,
		"one point five lakh":     150_000,
		"one lakh fifty thousand": 150_000,
		"do lakh":                 200_000,
		"PKR 12,500":              12_500,
	}
	for answer, expected := range tests {
		actual, ok := pricePKRFromAnswer(answer)
		if !ok || actual != expected {
			t.Errorf("pricePKRFromAnswer(%q) = (%d, %t), want (%d, true)", answer, actual, ok, expected)
		}
	}
}

func descriptionRequest(messageID uuid.UUID, text string) ExtractionRequest {
	return ExtractionRequest{
		MessageID:  messageID,
		SellerText: &text,
		FieldDefinitions: []FieldDefinition{
			{Key: "title", ValueType: ValueText, Required: true},
			{Key: "description", ValueType: ValueText, Required: true},
		},
	}
}

func fieldState(value string) FieldState {
	encoded, _ := json.Marshal(value)
	return FieldState{Value: encoded, Status: FieldProposed}
}
