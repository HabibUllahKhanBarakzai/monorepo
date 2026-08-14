package listing

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/prelovedpk/preloved/apps/api/internal/geo"
	"github.com/prelovedpk/preloved/apps/api/internal/validation"
)

func normalizeDraft(input Draft) Draft {
	input.Title = strings.Join(strings.Fields(input.Title), " ")
	input.Description = strings.TrimSpace(input.Description)
	input.Flaws = strings.TrimSpace(input.Flaws)
	input.City = strings.ToLower(strings.TrimSpace(input.City))
	if input.Kind == "" {
		input.Kind = KindSingle
	}
	if input.InventoryMode == "" {
		input.InventoryMode = InventoryOneOfOne
	}
	if input.Quantity == 0 && input.InventoryMode == InventoryOneOfOne {
		input.Quantity = 1
	}
	if input.Attributes == nil {
		input.Attributes = map[string]json.RawMessage{}
	}
	for index := range input.Variants {
		input.Variants[index].Name = strings.Join(strings.Fields(input.Variants[index].Name), " ")
		if input.Variants[index].InventoryMode == "" {
			input.Variants[index].InventoryMode = InventoryTracked
		}
		if input.Variants[index].Attributes == nil {
			input.Variants[index].Attributes = map[string]json.RawMessage{}
		}
	}
	return input
}

func validateDraft(input Draft) error {
	var problems []validation.Problem
	add := func(ok bool, field, code, message string) {
		if !ok {
			problems = append(problems, validation.Problem{Field: field, Code: code, Message: message})
		}
	}
	add(input.CategoryID != [16]byte{}, "category_id", "required", "Choose a category.")
	add(input.Kind == KindSingle || input.Kind == KindBundle, "kind", "unknown", "Choose a single item or bundle.")
	if len(input.Variants) == 0 {
		add(input.InventoryMode == InventoryOneOfOne || input.InventoryMode == InventoryTracked, "inventory_mode", "unknown", "Choose how inventory is tracked.")
		if input.InventoryMode == InventoryOneOfOne {
			add(input.Quantity == 1, "quantity", "one_of_one", "A one-of-one listing has exactly one item.")
		} else {
			add(input.Quantity >= 2 && input.Quantity <= 10_000, "quantity", "range", "Tracked inventory must be between 2 and 10,000.")
		}
		add(validPrice(input.PricePaisa), "price_paisa", "range", "Price must be between PKR 100 and PKR 1,000,000.")
	} else {
		add(len(input.Variants) <= 50, "variants", "maximum", "A listing can have up to 50 options.")
		seenNames := map[string]bool{}
		for index, variant := range input.Variants {
			prefix := fmt.Sprintf("variants.%d.", index)
			add(len(input.Variants) == 1 || (len(variant.Name) >= 1 && len(variant.Name) <= 80), prefix+"name", "length", "Name each option in 80 characters or fewer.")
			nameKey := strings.ToLower(variant.Name)
			add(!seenNames[nameKey], prefix+"name", "duplicate", "Each option needs a unique name.")
			seenNames[nameKey] = true
			add(variant.InventoryMode == InventoryOneOfOne || variant.InventoryMode == InventoryTracked, prefix+"inventory_mode", "unknown", "Choose how inventory is tracked.")
			if variant.InventoryMode == InventoryOneOfOne {
				add(variant.Quantity == 1, prefix+"quantity", "one_of_one", "A one-of-one option has exactly one item.")
			} else {
				add(variant.Quantity >= 1 && variant.Quantity <= 10_000, prefix+"quantity", "range", "Stock must be between 1 and 10,000.")
			}
			add(validPrice(variant.PricePaisa), prefix+"price_paisa", "range", "Price must be between PKR 100 and PKR 1,000,000.")
		}
	}
	add(len(input.Title) >= 5 && len(input.Title) <= 120, "title", "length", "Use 5 to 120 characters.")
	add(len(input.Description) >= 20 && len(input.Description) <= 3_000, "description", "length", "Describe the item in 20 to 3,000 characters.")
	add(len(input.Flaws) <= 1_000, "flaws", "length", "Keep condition notes under 1,000 characters.")
	add(knownCondition(input.Condition), "condition", "unknown", "Choose the item's condition.")
	_, cityKnown := geo.FindCity(input.City)
	add(cityKnown, "city", "unknown", "Choose a supported city.")
	add(len(input.MediaIDs) <= 8, "media_ids", "maximum", "A listing can have up to 8 photos.")
	seen := map[[16]byte]bool{}
	for _, id := range input.MediaIDs {
		add(!seen[id], "media_ids", "duplicate", "Each photo can only appear once.")
		seen[id] = true
	}
	return validation.InvalidIfAny(problems...)
}

func validateForSubmission(item Item) error {
	var problems []validation.Problem
	if len(item.Media) < 5 {
		problems = append(problems, validation.Problem{Field: "media_ids", Code: "minimum", Message: "Add at least 5 photos before submitting."})
	}
	return validation.InvalidIfAny(problems...)
}

func validPrice(price int64) bool {
	return price >= 10_000 && price <= 100_000_000
}

func knownCondition(value Condition) bool {
	return value == ConditionNewWithTags || value == ConditionLikeNew || value == ConditionGood || value == ConditionFair
}
