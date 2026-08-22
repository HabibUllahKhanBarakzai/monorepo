// Package marketplacesearch turns a buyer's natural-language request into
// inspectable catalogue filters. Listings remain owned by the listing package.
package marketplacesearch

import (
	"context"
	"errors"

	"github.com/prelovedpk/preloved/apps/api/internal/listing"
)

var ErrModelResponse = errors.New("invalid marketplace search model response")

type CategoryOption struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

type CityOption struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type InterpretationRequest struct {
	Query      string           `json:"query"`
	Categories []CategoryOption `json:"categories"`
	Cities     []CityOption     `json:"cities"`
	Conditions []string         `json:"conditions"`
}

type Interpretation struct {
	Query        string   `json:"query"`
	Summary      string   `json:"summary"`
	SearchText   *string  `json:"search_text"`
	CategorySlug *string  `json:"category_slug"`
	City         *string  `json:"city"`
	Condition    *string  `json:"condition"`
	MinPricePKR  *int64   `json:"min_price_pkr"`
	MaxPricePKR  *int64   `json:"max_price_pkr"`
	Size         *string  `json:"size"`
	Color        *string  `json:"color"`
	Occasion     *string  `json:"occasion"`
	Understood   []string `json:"understood"`
}

type Interpreter interface {
	Interpret(context.Context, InterpretationRequest) (Interpretation, error)
}

type Result struct {
	Interpretation Interpretation
	Listings       []listing.PublicSummary
	Degraded       bool
}
