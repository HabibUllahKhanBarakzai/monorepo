// Package listingintake owns the seller conversation that builds a listing
// draft. Product state remains in Go; model providers only propose patches.
package listingintake

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type FieldValueType string
type FieldStatus string
type Confidence string
type EvidenceKind string

const (
	ValueText            FieldValueType = "text"
	ValuePositiveInteger FieldValueType = "positive_integer"
	ValueInteger         FieldValueType = "integer"
	ValueDecimal         FieldValueType = "decimal"
	ValueBoolean         FieldValueType = "boolean"
	ValueTextList        FieldValueType = "text_list"

	FieldProposed  FieldStatus = "proposed"
	FieldConfirmed FieldStatus = "confirmed"

	ConfidenceHigh   Confidence = "high"
	ConfidenceMedium Confidence = "medium"
	ConfidenceLow    Confidence = "low"

	EvidenceExplicitText        EvidenceKind = "explicit_text"
	EvidenceExplicitChoice      EvidenceKind = "explicit_choice"
	EvidenceImageObservation    EvidenceKind = "image_observation"
	EvidenceModelInterpretation EvidenceKind = "model_interpretation"
	EvidenceInferred            EvidenceKind = "inferred"
)

type FieldDefinition struct {
	Key           string         `json:"key"`
	Question      string         `json:"question"`
	ValueType     FieldValueType `json:"value_type"`
	Required      bool           `json:"required"`
	AllowedValues []string       `json:"allowed_values"`
}

type Evidence struct {
	Kind     EvidenceKind `json:"kind"`
	SourceID uuid.UUID    `json:"source_id"`
	Excerpt  *string      `json:"excerpt"`
}

type FieldState struct {
	Value          json.RawMessage `json:"value"`
	Status         FieldStatus     `json:"status"`
	Evidence       Evidence        `json:"evidence"`
	Confidence     Confidence      `json:"confidence"`
	ReviewRequired bool            `json:"review_required"`
	Skipped        bool            `json:"skipped"`
}

type Fields map[string]FieldState

type Media struct {
	ID  uuid.UUID `json:"id"`
	URL string    `json:"url"`
}

type ExtractionRequest struct {
	SessionID        uuid.UUID         `json:"session_id"`
	TurnSeq          int32             `json:"turn_seq"`
	MessageID        uuid.UUID         `json:"message_id"`
	SellerText       *string           `json:"seller_text"`
	Media            []Media           `json:"media"`
	FieldDefinitions []FieldDefinition `json:"field_definitions"`
	RequestedField   *FieldDefinition  `json:"requested_field,omitempty"`
	CurrentFields    Fields            `json:"current_fields"`
}

type ExtractedPatch struct {
	Field                  string          `json:"field"`
	Value                  json.RawMessage `json:"value"`
	EvidenceKind           EvidenceKind    `json:"evidence_kind"`
	EvidenceSourcePosition int             `json:"evidence_source_position"`
	EvidenceExcerpt        *string         `json:"evidence_excerpt"`
	Confidence             Confidence      `json:"confidence"`
}

type ExtractionResult struct {
	Patches []ExtractedPatch `json:"patches"`
}

type Patch struct {
	Field          string          `json:"field"`
	Value          json.RawMessage `json:"value"`
	Evidence       Evidence        `json:"evidence"`
	Confidence     Confidence      `json:"confidence"`
	ReviewRequired bool            `json:"review_required"`
}

type Question struct {
	Field string `json:"field"`
	Text  string `json:"text"`
}

type HistoryEntry struct {
	MessageID      uuid.UUID `json:"message_id"`
	SellerText     *string   `json:"seller_text"`
	NextQuestion   *Question `json:"next_question"`
	ReadyForReview bool      `json:"ready_for_review"`
}

type Session struct {
	ID           uuid.UUID      `json:"id"`
	CategoryID   uuid.UUID      `json:"category_id"`
	Fields       Fields         `json:"fields"`
	StateVersion int32          `json:"state_version"`
	NextTurnSeq  int32          `json:"next_turn_seq"`
	Status       string         `json:"status"`
	NextQuestion *Question      `json:"next_question"`
	History      []HistoryEntry `json:"history"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
}

type TurnInput struct {
	TurnSeq       int32
	MessageID     uuid.UUID
	Text          *string
	MediaIDs      []uuid.UUID
	ConfirmFields []string
}

type TurnResult struct {
	SessionID      uuid.UUID `json:"session_id"`
	TurnSeq        int32     `json:"turn_seq"`
	NextTurnSeq    int32     `json:"next_turn_seq"`
	StateVersion   int32     `json:"state_version"`
	Fields         Fields    `json:"fields"`
	Patches        []Patch   `json:"patches"`
	NextQuestion   *Question `json:"next_question"`
	ReadyForReview bool      `json:"ready_for_review"`
	Degraded       bool      `json:"degraded"`
	ErrorCode      *string   `json:"error_code"`
}
