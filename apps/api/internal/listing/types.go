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
	PricePKR      int64
	City          string
	CodEnabled    bool
	MediaIDs      []uuid.UUID
	Attributes    map[string]json.RawMessage
	Variants      []VariantDraft
}

type VariantDraft struct {
	ID            uuid.UUID
	Name          string
	InventoryMode InventoryMode
	Quantity      int32
	PricePKR      int64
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
	Key           string
	LabelEn       string
	LabelUr       string
	Question      string
	ValueKind     string
	AllowedValues []string
	Unit          *string
	Scope         AttributeScope
	Required      bool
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
	PricePKR          int64
	City              string
	CodEnabled        bool
	ModerationNote    *string
	Version           int32
	Media             []Medium
	Attributes        []AttributeValue
	Variants          []Variant
	CreatedAt         time.Time
	UpdatedAt         time.Time
	Seller            *PublicSeller
}

type PublicSeller struct {
	UserID         uuid.UUID
	Handle         string
	Kind           string
	StorefrontName *string
	JoinedAt       time.Time
	Reputation     SellerReputation
}

type SellerReputation struct {
	ItemsSold     int64
	AverageRating float64
	ReviewCount   int64
	Histogram     map[int]int64
}

type PublicFilters struct {
	SearchQuery  string
	CategorySlug string
	City         string
	Condition    Condition
	MinPricePKR  int64
	MaxPricePKR  int64
}

type PublicSummary struct {
	ID             uuid.UUID
	Title          string
	CategorySlug   string
	CategoryNameEn string
	Condition      Condition
	City           string
	PricePKR       int64
	Brand          *string
	CoverURL       *string
	PublishedAt    time.Time
}

type Variant struct {
	ID                uuid.UUID
	Name              string
	IsDefault         bool
	InventoryMode     InventoryMode
	QuantityTotal     int32
	QuantityAvailable int32
	QuantityReserved  int32
	PricePKR          int64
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
	PricePKR          int64
	Version           int32
	CoverURL          *string
	UpdatedAt         time.Time
}
