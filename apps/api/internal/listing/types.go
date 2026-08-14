// Package listing owns seller offers and coordinates their catalogue identity,
// purchasable variant, inventory, media, and lifecycle rules.
package listing

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Kind string
type InventoryMode string
type Status string
type Condition string
type Action string
type AttributeScope string

const (
	KindSingle Kind = "single"
	KindBundle Kind = "bundle"

	InventoryOneOfOne InventoryMode = "one_of_one"
	InventoryTracked  InventoryMode = "tracked"

	StatusDraft             Status = "draft"
	StatusPendingModeration Status = "pending_moderation"
	StatusPublished         Status = "published"
	StatusPaused            Status = "paused"
	StatusReserved          Status = "reserved"
	StatusSold              Status = "sold"
	StatusRejected          Status = "rejected"
	StatusArchived          Status = "archived"

	ConditionNewWithTags Condition = "new_with_tags"
	ConditionLikeNew     Condition = "like_new"
	ConditionGood        Condition = "good"
	ConditionFair        Condition = "fair"

	ActionSubmit   Action = "submit"
	ActionPause    Action = "pause"
	ActionResume   Action = "resume"
	ActionMarkSold Action = "mark_sold"
	ActionArchive  Action = "archive"

	AttributeScopeProduct AttributeScope = "product"
	AttributeScopeVariant AttributeScope = "variant"
)

type Draft struct {
	CategoryID    uuid.UUID
	Kind          Kind
	InventoryMode InventoryMode
	Quantity      int32
	Title         string
	Description   string
	Flaws         string
	Condition     Condition
	PricePaisa    int64
	City          string
	MediaIDs      []uuid.UUID
	Attributes    map[string]json.RawMessage
	Variants      []VariantDraft
}

type VariantDraft struct {
	ID            uuid.UUID
	Name          string
	InventoryMode InventoryMode
	Quantity      int32
	PricePaisa    int64
	Attributes    map[string]json.RawMessage
}

type Update struct {
	Draft
	ExpectedVersion int32
}

type Category struct {
	ID     uuid.UUID
	Slug   string
	NameEn string
	NameUr string
	Fields []AttributeDefinition
}

type AttributeDefinition struct {
	Key       string
	LabelEn   string
	LabelUr   string
	ValueKind string
	Unit      *string
	Scope     AttributeScope
	Required  bool
}

type AttributeValue struct {
	Key       string
	LabelEn   string
	LabelUr   string
	ValueKind string
	Unit      *string
	Value     json.RawMessage
}

type Medium struct {
	ID       uuid.UUID
	URL      string
	AltText  string
	Position int32
}

type Item struct {
	ID                uuid.UUID
	ProductID         uuid.UUID
	VariantID         uuid.UUID
	ProductTypeID     uuid.UUID
	CategoryID        uuid.UUID
	CategorySlug      string
	CategoryNameEn    string
	Kind              Kind
	InventoryMode     InventoryMode
	QuantityTotal     int32
	QuantityAvailable int32
	QuantityReserved  int32
	Status            Status
	Title             string
	Description       string
	Flaws             string
	Condition         Condition
	PricePaisa        int64
	City              string
	ModerationNote    *string
	Version           int32
	Media             []Medium
	Attributes        []AttributeValue
	Variants          []Variant
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type Variant struct {
	ID                uuid.UUID
	Name              string
	IsDefault         bool
	InventoryMode     InventoryMode
	QuantityTotal     int32
	QuantityAvailable int32
	QuantityReserved  int32
	PricePaisa        int64
	Attributes        []AttributeValue
}

type Summary struct {
	ID                uuid.UUID
	CategoryNameEn    string
	InventoryMode     InventoryMode
	QuantityAvailable int32
	QuantityTotal     int32
	Status            Status
	Title             string
	PricePaisa        int64
	Version           int32
	CoverURL          *string
	UpdatedAt         time.Time
}
