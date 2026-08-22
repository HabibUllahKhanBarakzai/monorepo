package marketplacesearch

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/prelovedpk/preloved/apps/api/internal/geo"
	"github.com/prelovedpk/preloved/apps/api/internal/listing"
	"github.com/prelovedpk/preloved/apps/api/internal/validation"
)

const maximumQueryLength = 500

type ListingCatalogue interface {
	Categories(context.Context) ([]listing.Category, error)
	ListPublic(context.Context, listing.PublicFilters) ([]listing.PublicSummary, error)
}

type Service struct {
	listings    ListingCatalogue
	interpreter Interpreter
	timeout     time.Duration
}

func NewService(listings ListingCatalogue, interpreter Interpreter, timeout time.Duration) *Service {
	if timeout <= 0 || timeout > 8*time.Second {
		timeout = 8 * time.Second
	}
	return &Service{listings: listings, interpreter: interpreter, timeout: timeout}
}

// Search interprets first, validates every model-produced value against the
// catalogue vocabulary, then executes the resulting buyer-visible filters.
func (s *Service) Search(ctx context.Context, query, conditionOverride string) (Result, error) {
	query = strings.TrimSpace(query)
	if query == "" || len([]rune(query)) > maximumQueryLength {
		return Result{}, validation.Invalid{Problems: []validation.Problem{{
			Field: "query", Code: "length", Message: "Describe what you are looking for in 500 characters or fewer.",
		}}}
	}
	categories, err := s.listings.Categories(ctx)
	if err != nil {
		return Result{}, fmt.Errorf("list search categories: %w", err)
	}
	request := interpretationRequest(query, categories)
	modelCtx, cancel := context.WithTimeout(ctx, s.timeout)
	interpretation, modelErr := s.interpreter.Interpret(modelCtx, request)
	cancel()
	degraded := modelErr != nil
	if degraded {
		interpretation = fallbackInterpretation(query, request)
	}
	interpretation = normaliseInterpretation(query, interpretation, request)
	if validCondition(conditionOverride) {
		value := conditionOverride
		interpretation.Condition = &value
		interpretation.Understood = appendUnique(interpretation.Understood, conditionLabel(value))
	}

	filters := listing.PublicFilters{}
	if interpretation.SearchText != nil {
		filters.SearchQuery = *interpretation.SearchText
	}
	if interpretation.CategorySlug != nil {
		filters.CategorySlug = *interpretation.CategorySlug
	}
	if interpretation.City != nil {
		filters.City = *interpretation.City
	}
	if interpretation.Condition != nil {
		filters.Condition = listing.Condition(*interpretation.Condition)
	}
	if interpretation.MinPricePKR != nil {
		filters.MinPricePKR = *interpretation.MinPricePKR
	}
	if interpretation.MaxPricePKR != nil {
		filters.MaxPricePKR = *interpretation.MaxPricePKR
	}
	items, err := s.listings.ListPublic(ctx, filters)
	if err != nil {
		return Result{}, err
	}
	// Natural-language preferences are priorities, not a SQL AND trap. When no
	// exact row exists, relax the least reliable model classifications first so
	// a wrongly categorised but otherwise strong match remains visible.
	if len(items) == 0 && filters.CategorySlug != "" {
		filters.CategorySlug = ""
		items, err = s.listings.ListPublic(ctx, filters)
	}
	if len(items) == 0 && err == nil && filters.Condition != "" && conditionOverride == "" {
		filters.Condition = ""
		items, err = s.listings.ListPublic(ctx, filters)
	}
	if len(items) == 0 && err == nil && filters.City != "" {
		filters.City = ""
		items, err = s.listings.ListPublic(ctx, filters)
	}
	if err != nil {
		return Result{}, err
	}
	return Result{Interpretation: interpretation, Listings: items, Degraded: degraded}, nil
}

func interpretationRequest(query string, categories []listing.Category) InterpretationRequest {
	request := InterpretationRequest{Query: query, Conditions: []string{"new_with_tags", "like_new", "good", "fair"}}
	for _, category := range categories {
		request.Categories = append(request.Categories, CategoryOption{Slug: category.Slug, Name: category.NameEn})
	}
	for _, city := range geo.Cities {
		request.Cities = append(request.Cities, CityOption{Code: city.Code, Name: city.NameEn})
	}
	return request
}

func normaliseInterpretation(query string, value Interpretation, request InterpretationRequest) Interpretation {
	value.Query = query
	value.Summary = strings.TrimSpace(value.Summary)
	if value.Summary == "" {
		value.Summary = "I turned your request into catalogue filters you can inspect and change."
	}
	value.SearchText = cleanOptional(value.SearchText, 80)
	value.Size = cleanOptional(value.Size, 30)
	value.Color = cleanOptional(value.Color, 30)
	value.Occasion = cleanOptional(value.Occasion, 50)
	value.CategorySlug = memberOptional(value.CategorySlug, categorySlugs(request.Categories))
	value.City = memberOptional(value.City, cityCodes(request.Cities))
	value.Condition = memberOptional(value.Condition, request.Conditions)
	value.MinPricePKR = positiveOptional(value.MinPricePKR)
	value.MaxPricePKR = positiveOptional(value.MaxPricePKR)
	if value.MinPricePKR != nil && value.MaxPricePKR != nil && *value.MinPricePKR > *value.MaxPricePKR {
		value.MinPricePKR = nil
	}
	value.Understood = interpretationChips(value, request)
	return value
}

func interpretationChips(value Interpretation, request InterpretationRequest) []string {
	chips := []string{}
	if value.CategorySlug != nil {
		for _, category := range request.Categories {
			if category.Slug == *value.CategorySlug {
				chips = append(chips, category.Name)
				break
			}
		}
	}
	if value.Size != nil {
		chips = append(chips, "Size "+*value.Size)
	}
	if value.MaxPricePKR != nil {
		chips = append(chips, "Up to PKR "+comma(*value.MaxPricePKR))
	}
	if value.MinPricePKR != nil {
		chips = append(chips, "From PKR "+comma(*value.MinPricePKR))
	}
	if value.City != nil {
		for _, city := range request.Cities {
			if city.Code == *value.City {
				chips = append(chips, city.Name)
				break
			}
		}
	}
	if value.Color != nil {
		chips = append(chips, *value.Color)
	}
	if value.Occasion != nil {
		chips = append(chips, *value.Occasion)
	}
	if value.Condition != nil {
		chips = append(chips, conditionLabel(*value.Condition))
	}
	return chips
}

var pricePattern = regexp.MustCompile(`(?i)(?:under|below|max(?:imum)?|se kam|tak)[^0-9]*(\d+(?:\.\d+)?)\s*(k|hazar|hazaar|lakh|lac)?`)
var priceSuffixPattern = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)\s*(k|hazar|hazaar|lakh|lac)?\s*(?:se kam|tak)`)

func fallbackInterpretation(query string, request InterpretationRequest) Interpretation {
	lower := strings.ToLower(query)
	value := Interpretation{Query: query, Summary: "I used the details I could recognise while AI search was temporarily slow."}
	for _, city := range request.Cities {
		if strings.Contains(lower, strings.ToLower(city.Name)) || strings.Contains(lower, city.Code) {
			code := city.Code
			value.City = &code
			break
		}
	}
	for _, category := range request.Categories {
		if strings.Contains(lower, strings.ToLower(category.Name)) || strings.Contains(lower, category.Slug) {
			slug := category.Slug
			value.CategorySlug = &slug
			break
		}
	}
	if value.CategorySlug == nil && regexp.MustCompile(`(?i)formal|wedding|shaadi|shadi|bridal|mehndi|jora|joda`).MatchString(lower) {
		for _, category := range request.Categories {
			if category.Slug == "formal-wear" {
				slug := category.Slug
				value.CategorySlug = &slug
				break
			}
		}
	}
	match := pricePattern.FindStringSubmatch(lower)
	if len(match) == 0 {
		match = priceSuffixPattern.FindStringSubmatch(lower)
	}
	if len(match) > 1 {
		amount, _ := strconv.ParseFloat(match[1], 64)
		if len(match) > 2 {
			switch match[2] {
			case "k", "hazar", "hazaar":
				amount *= 1000
			case "lakh", "lac":
				amount *= 100000
			}
		}
		price := int64(amount)
		if price > 0 {
			value.MaxPricePKR = &price
		}
	}
	colors := map[string]string{"black": "Black", "kala": "Black", "kaala": "Black", "white": "White", "safed": "White", "red": "Red", "laal": "Red", "yellow": "Yellow", "peela": "Yellow", "blue": "Blue", "neela": "Blue", "green": "Green", "hara": "Green"}
	for term, label := range colors {
		if strings.Contains(lower, term) {
			color := label
			value.Color = &color
			search := strings.ToLower(label)
			value.SearchText = &search
			break
		}
	}
	return value
}

func cleanOptional(value *string, max int) *string {
	if value == nil {
		return nil
	}
	cleaned := strings.TrimSpace(*value)
	if cleaned == "" {
		return nil
	}
	runes := []rune(cleaned)
	if len(runes) > max {
		cleaned = string(runes[:max])
	}
	return &cleaned
}
func memberOptional(value *string, allowed []string) *string {
	value = cleanOptional(value, 80)
	if value == nil {
		return nil
	}
	for _, candidate := range allowed {
		if *value == candidate {
			return value
		}
	}
	return nil
}
func positiveOptional(value *int64) *int64 {
	if value == nil || *value <= 0 || *value > 10000000 {
		return nil
	}
	return value
}
func categorySlugs(values []CategoryOption) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		result = append(result, value.Slug)
	}
	return result
}
func cityCodes(values []CityOption) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		result = append(result, value.Code)
	}
	return result
}
func validCondition(value string) bool {
	for _, candidate := range []string{"new_with_tags", "like_new", "good", "fair"} {
		if value == candidate {
			return true
		}
	}
	return false
}
func conditionLabel(value string) string {
	return map[string]string{"new_with_tags": "New with tags", "like_new": "Like new", "good": "Good", "fair": "Fair"}[value]
}
func appendUnique(values []string, value string) []string {
	for _, existing := range values {
		if existing == value {
			return values
		}
	}
	return append(values, value)
}
func comma(value int64) string {
	raw := strconv.FormatInt(value, 10)
	for i := len(raw) - 3; i > 0; i -= 3 {
		raw = raw[:i] + "," + raw[i:]
	}
	return raw
}
