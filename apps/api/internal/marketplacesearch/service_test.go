package marketplacesearch

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/prelovedpk/preloved/apps/api/internal/listing"
)

type interpreterFunc func(context.Context, InterpretationRequest) (Interpretation, error)

func (f interpreterFunc) Interpret(ctx context.Context, request InterpretationRequest) (Interpretation, error) {
	return f(ctx, request)
}

type catalogueStub struct {
	filters       listing.PublicFilters
	items         []listing.PublicSummary
	strictlyEmpty bool
	calls         []listing.PublicFilters
}

func (c *catalogueStub) Categories(context.Context) ([]listing.Category, error) {
	return []listing.Category{{ID: uuid.New(), Slug: "formal-wear", NameEn: "Formal & occasion wear"}}, nil
}
func (c *catalogueStub) ListPublic(_ context.Context, filters listing.PublicFilters) ([]listing.PublicSummary, error) {
	c.filters = filters
	c.calls = append(c.calls, filters)
	if c.strictlyEmpty && filters.CategorySlug != "" {
		return []listing.PublicSummary{}, nil
	}
	return c.items, nil
}

func TestSearchUsesOnlyModelValuesAcceptedByTheCatalogue(t *testing.T) {
	catalogue := &catalogueStub{items: []listing.PublicSummary{{ID: uuid.New(), Title: "White bridal dress"}}}
	service := NewService(catalogue, interpreterFunc(func(_ context.Context, _ InterpretationRequest) (Interpretation, error) {
		search, category, city, condition, size := "white bridal", "formal-wear", "made-up-city", "good", "M"
		maxPrice := int64(200000)
		return Interpretation{Summary: "A white formal in your budget.", SearchText: &search, CategorySlug: &category, City: &city, Condition: &condition, Size: &size, MaxPricePKR: &maxPrice}, nil
	}), time.Second)

	result, err := service.Search(context.Background(), "white bridal under 200k", "")
	if err != nil {
		t.Fatal(err)
	}
	if result.Degraded {
		t.Fatal("successful model interpretation was marked degraded")
	}
	if catalogue.filters.SearchQuery != "white bridal" || catalogue.filters.CategorySlug != "formal-wear" || catalogue.filters.City != "" || catalogue.filters.Condition != listing.ConditionGood || catalogue.filters.MaxPricePKR != 200000 {
		t.Fatalf("normalised filters = %+v", catalogue.filters)
	}
	if len(result.Interpretation.Understood) != 4 {
		t.Fatalf("understood chips = %v", result.Interpretation.Understood)
	}
}

func TestSearchKeepsACloseAlternativeWhenTheModelMisclassifiesItsCategory(t *testing.T) {
	catalogue := &catalogueStub{strictlyEmpty: true, items: []listing.PublicSummary{{ID: uuid.New(), Title: "White bridal dress"}}}
	service := NewService(catalogue, interpreterFunc(func(_ context.Context, _ InterpretationRequest) (Interpretation, error) {
		search, category := "white bridal", "formal-wear"
		return Interpretation{SearchText: &search, CategorySlug: &category}, nil
	}), time.Second)
	result, err := service.Search(context.Background(), "white bridal dress", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Listings) != 1 || catalogue.filters.CategorySlug != "" {
		t.Fatalf("relaxed results/filters = %v / %+v", result.Listings, catalogue.filters)
	}
}

func TestSearchFallsBackForRomanUrduWhenTheModelIsSlow(t *testing.T) {
	catalogue := &catalogueStub{}
	service := NewService(catalogue, interpreterFunc(func(context.Context, InterpretationRequest) (Interpretation, error) {
		return Interpretation{}, errors.New("provider unavailable")
	}), time.Second)
	result, err := service.Search(context.Background(), "Shaadi ka jora 20 hazar se kam Lahore mein", "")
	if err != nil {
		t.Fatal(err)
	}
	if !result.Degraded {
		t.Fatal("fallback was not disclosed")
	}
	first := catalogue.calls[0]
	if first.CategorySlug != "formal-wear" || first.City != "lahore" || first.MaxPricePKR != 20000 {
		t.Fatalf("fallback filters = %+v", first)
	}
}
