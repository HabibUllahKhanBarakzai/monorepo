package listing

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/google/uuid"

	"github.com/prelovedpk/preloved/apps/api/internal/pg"
	"github.com/prelovedpk/preloved/apps/api/internal/store"
	"github.com/prelovedpk/preloved/apps/api/internal/validation"
)

type URLResolver interface {
	PublicURL(objectKey string) string
}

type Service struct {
	db       *pg.DB
	resolver URLResolver
}

func NewService(db *pg.DB, resolver URLResolver) *Service {
	return &Service{db: db, resolver: resolver}
}

func (s *Service) Categories(ctx context.Context) ([]Category, error) {
	rows, err := s.db.Read().ListActiveLeafCategories(ctx)
	if err != nil {
		return nil, fmt.Errorf("list listing categories: %w", err)
	}
	result := make([]Category, 0, len(rows))
	for _, row := range rows {
		fields, err := s.db.Read().ListCategoryAttributeDefinitions(ctx, row.ID)
		if err != nil {
			return nil, fmt.Errorf("list category attributes: %w", err)
		}
		category := Category{ID: row.ID, Slug: row.Slug, NameEn: row.NameEn, NameUr: row.NameUr, Fields: []AttributeDefinition{}}
		for _, field := range fields {
			var allowedValues []string
			if err := json.Unmarshal(field.AllowedValues, &allowedValues); err != nil {
				return nil, fmt.Errorf("decode allowed values for %s: %w", field.Key, err)
			}
			category.Fields = append(category.Fields, AttributeDefinition{
				Key: field.Key, LabelEn: field.LabelEn, LabelUr: field.LabelUr, Question: field.Question,
				ValueKind: field.ValueKind, AllowedValues: allowedValues, Unit: field.Unit,
				Scope: AttributeScope(field.ValueScope), Required: field.Required,
			})
		}
		result = append(result, category)
	}
	return result, nil
}

func (s *Service) Create(ctx context.Context, sellerUserID uuid.UUID, draft Draft) (Item, error) {
	draft = normalizeDraft(draft)
	if err := validateDraft(draft); err != nil {
		return Item{}, err
	}
	if err := s.validateReferences(ctx, sellerUserID, draft); err != nil {
		return Item{}, err
	}

	var listingID uuid.UUID
	err := s.db.Write(ctx, func(q *store.Queries) error {
		productType, err := q.FetchDefaultProductTypeForCategory(ctx, draft.CategoryID)
		if err != nil {
			return err
		}
		product, err := q.InsertProduct(ctx, store.InsertProductParams{
			ProductTypeID:   productType.ID,
			CategoryID:      draft.CategoryID,
			CreatedByUserID: &sellerUserID,
			Title:           draft.Title,
			Description:     draft.Description,
		})
		if err != nil {
			return err
		}
		created, err := q.InsertListing(ctx, store.InsertListingParams{
			SellerUserID: sellerUserID, ProductID: product.ID, Kind: string(draft.Kind),
			Flaws: draft.Flaws, ConditionGrade: string(draft.Condition),
			City: draft.City, CodEnabled: draft.CodEnabled,
		})
		if err != nil {
			return err
		}
		listingID = created.ID
		if err := replaceDetails(ctx, q, productType.ID, product.ID, created.ID, draft, nil); err != nil {
			return err
		}
		return q.InsertListingStatusEvent(ctx, store.InsertListingStatusEventParams{
			ListingID: created.ID, ActorUserID: sellerUserID, ToStatus: string(StatusDraft),
		})
	})
	if err != nil {
		return Item{}, fmt.Errorf("create listing: %w", err)
	}
	return s.FetchOwned(ctx, sellerUserID, listingID)
}

func (s *Service) Update(ctx context.Context, sellerUserID, listingID uuid.UUID, update Update) (Item, error) {
	update.Draft = normalizeDraft(update.Draft)
	if err := validateDraft(update.Draft); err != nil {
		return Item{}, err
	}
	if err := s.validateReferences(ctx, sellerUserID, update.Draft); err != nil {
		return Item{}, err
	}

	err := s.db.Write(ctx, func(q *store.Queries) error {
		current, err := q.LockOwnedListing(ctx, store.LockOwnedListingParams{ID: listingID, SellerUserID: sellerUserID})
		if err != nil {
			if pg.IsNotFound(err) {
				return ErrNotFound
			}
			return err
		}
		if Status(current.Status) == StatusPendingModeration {
			return ErrActionNotAllowed
		}
		if current.Version != update.ExpectedVersion {
			return ErrVersionConflict
		}
		productType, err := q.FetchDefaultProductTypeForCategory(ctx, update.CategoryID)
		if err != nil {
			return err
		}
		if _, err := q.UpdateProduct(ctx, store.UpdateProductParams{
			ProductTypeID: productType.ID, CategoryID: update.CategoryID,
			Title: update.Title, Description: update.Description, ID: current.ProductID,
		}); err != nil {
			return err
		}
		_, err = q.UpdateOwnedListing(ctx, store.UpdateOwnedListingParams{
			Kind: string(update.Kind), Flaws: update.Flaws,
			ConditionGrade: string(update.Condition), City: update.City, CodEnabled: update.CodEnabled,
			ID: listingID, SellerUserID: sellerUserID, ExpectedVersion: update.ExpectedVersion,
		})
		if err != nil {
			if pg.IsNotFound(err) {
				return ErrVersionConflict
			}
			return err
		}
		currentOffers, err := q.ListLockedListingVariantOffers(ctx, listingID)
		if err != nil {
			return err
		}
		return replaceDetails(ctx, q, productType.ID, current.ProductID, listingID, update.Draft, currentOffers)
	})
	if err != nil {
		return Item{}, err
	}
	return s.FetchOwned(ctx, sellerUserID, listingID)
}

func (s *Service) FetchOwned(ctx context.Context, sellerUserID, listingID uuid.UUID) (Item, error) {
	row, err := s.db.Read().FetchOwnedListing(ctx, store.FetchOwnedListingParams{ID: listingID, SellerUserID: sellerUserID})
	if err != nil {
		if pg.IsNotFound(err) {
			return Item{}, ErrNotFound
		}
		return Item{}, fmt.Errorf("fetch listing: %w", err)
	}
	item := itemFrom(row)
	return s.hydrate(ctx, item)
}

// FetchPublic exposes only marketplace-visible states. Drafts, moderation and
// rejected content remain indistinguishable from a missing listing to buyers.
func (s *Service) FetchPublic(ctx context.Context, listingID uuid.UUID) (Item, error) {
	row, err := s.db.Read().FetchPublicListing(ctx, listingID)
	if err != nil {
		if pg.IsNotFound(err) {
			return Item{}, ErrNotFound
		}
		return Item{}, fmt.Errorf("fetch public listing: %w", err)
	}
	item, err := s.hydrate(ctx, publicItemFrom(row))
	if err != nil {
		return Item{}, err
	}
	reputation, err := s.db.Read().FetchSellerReputation(ctx, row.SellerUserID)
	if err != nil {
		return Item{}, fmt.Errorf("fetch seller reputation: %w", err)
	}
	item.Seller.Reputation = SellerReputation{ItemsSold: reputation.ItemsSold, AverageRating: reputation.AverageRating,
		ReviewCount: reputation.ReviewCount, Histogram: map[int]int64{5: reputation.Rating5, 4: reputation.Rating4, 3: reputation.Rating3, 2: reputation.Rating2, 1: reputation.Rating1}}
	return item, nil
}

// ListPublic returns the catalogue projection only. It deliberately excludes
// seller-private fields and every listing state that cannot be bought.
func (s *Service) ListPublic(ctx context.Context, filters PublicFilters) ([]PublicSummary, error) {
	filters.SearchQuery = strings.TrimSpace(filters.SearchQuery)
	filters.CategorySlug = strings.TrimSpace(filters.CategorySlug)
	filters.City = strings.TrimSpace(filters.City)

	rows, err := s.db.Read().ListPublicListings(ctx, store.ListPublicListingsParams{
		SearchQuery:  filters.SearchQuery,
		CategorySlug: filters.CategorySlug,
		City:         filters.City,
		Condition:    string(filters.Condition),
		MinPricePkr:  filters.MinPricePKR,
		MaxPricePkr:  filters.MaxPricePKR,
	})
	if err != nil {
		return nil, fmt.Errorf("list public listings: %w", err)
	}

	result := make([]PublicSummary, 0, len(rows))
	for _, row := range rows {
		var coverURL *string
		if row.CoverObjectKey != nil {
			url := s.resolver.PublicURL(*row.CoverObjectKey)
			coverURL = &url
		}
		var brand *string
		if value := strings.TrimSpace(row.Brand); value != "" {
			brand = &value
		}
		result = append(result, PublicSummary{
			ID: row.ID, Title: row.Title, CategorySlug: row.CategorySlug,
			CategoryNameEn: row.CategoryNameEn, Condition: Condition(row.ConditionGrade),
			City: row.City, PricePKR: row.PricePkr, Brand: brand,
			CoverURL: coverURL, PublishedAt: row.PublishedAt.Time,
		})
	}
	return result, nil
}

func (s *Service) hydrate(ctx context.Context, item Item) (Item, error) {
	mediaRows, err := s.db.Read().ListListingMedia(ctx, item.ID)
	if err != nil {
		return Item{}, fmt.Errorf("list listing media: %w", err)
	}
	item.Media = []Medium{}
	for _, medium := range mediaRows {
		item.Media = append(item.Media, Medium{ID: medium.ID, URL: s.resolver.PublicURL(medium.ObjectKey), AltText: medium.AltText, Position: medium.SortOrder})
	}
	attributeRows, err := s.db.Read().ListListingAttributeValues(ctx, item.ID)
	if err != nil {
		return Item{}, fmt.Errorf("list listing attributes: %w", err)
	}
	item.Attributes = []AttributeValue{}
	for _, attribute := range attributeRows {
		item.Attributes = append(item.Attributes, AttributeValue{
			Key: attribute.Key, LabelEn: attribute.LabelEn, LabelUr: attribute.LabelUr,
			ValueKind: attribute.ValueKind, Unit: attribute.Unit, Value: json.RawMessage(attribute.Value),
		})
	}
	variantRows, err := s.db.Read().ListListingVariants(ctx, item.ID)
	if err != nil {
		return Item{}, fmt.Errorf("list listing variants: %w", err)
	}
	item.Variants = make([]Variant, 0, len(variantRows))
	for _, row := range variantRows {
		variant := Variant{
			ID: row.ID, Name: row.Name, IsDefault: row.IsDefault,
			InventoryMode: InventoryMode(row.InventoryMode), PricePKR: row.PricePkr,
			QuantityTotal: row.QuantityTotal, QuantityAvailable: row.QuantityAvailable,
			QuantityReserved: row.QuantityReserved, Attributes: []AttributeValue{},
		}
		values, err := s.db.Read().ListVariantAttributeValues(ctx, row.ID)
		if err != nil {
			return Item{}, fmt.Errorf("list variant attributes: %w", err)
		}
		for _, attribute := range values {
			variant.Attributes = append(variant.Attributes, AttributeValue{
				Key: attribute.Key, LabelEn: attribute.LabelEn, LabelUr: attribute.LabelUr,
				ValueKind: attribute.ValueKind, Unit: attribute.Unit, Value: json.RawMessage(attribute.Value),
			})
		}
		item.Variants = append(item.Variants, variant)
	}
	return item, nil
}

func (s *Service) ListOwned(ctx context.Context, sellerUserID uuid.UUID) ([]Summary, error) {
	rows, err := s.db.Read().ListOwnedListings(ctx, sellerUserID)
	if err != nil {
		return nil, fmt.Errorf("list seller listings: %w", err)
	}
	result := make([]Summary, 0, len(rows))
	for _, row := range rows {
		var coverURL *string
		if row.CoverObjectKey != nil {
			url := s.resolver.PublicURL(*row.CoverObjectKey)
			coverURL = &url
		}
		result = append(result, Summary{
			ID: row.ID, CategoryNameEn: row.CategoryNameEn, InventoryMode: InventoryMode(row.InventoryMode),
			QuantityAvailable: row.QuantityAvailable, QuantityTotal: row.QuantityTotal,
			Status: Status(row.Status), Title: row.Title, PricePKR: row.PricePkr,
			Version: row.Version, CoverURL: coverURL, UpdatedAt: row.UpdatedAt.Time,
		})
	}
	return result, nil
}

func (s *Service) Act(ctx context.Context, sellerUserID, listingID uuid.UUID, action Action) (Item, error) {
	item, err := s.FetchOwned(ctx, sellerUserID, listingID)
	if err != nil {
		return Item{}, err
	}
	to, allowed := transition(item.Status, action)
	if !allowed {
		return Item{}, ErrActionNotAllowed
	}
	if action == ActionSubmit {
		if err := s.validateSubmission(ctx, item); err != nil {
			return Item{}, err
		}
	}
	err = s.db.Write(ctx, func(q *store.Queries) error {
		_, err := q.UpdateListingStatus(ctx, store.UpdateListingStatusParams{
			ID: listingID, SellerUserID: sellerUserID,
			FromStatus: string(item.Status), ToStatus: string(to),
		})
		if err != nil {
			if pg.IsNotFound(err) {
				return ErrVersionConflict
			}
			return err
		}
		from := string(item.Status)
		return q.InsertListingStatusEvent(ctx, store.InsertListingStatusEventParams{
			ListingID: listingID, ActorUserID: sellerUserID, FromStatus: &from, ToStatus: string(to),
		})
	})
	if err != nil {
		return Item{}, err
	}
	return s.FetchOwned(ctx, sellerUserID, listingID)
}

func (s *Service) ReserveInventory(ctx context.Context, listingID uuid.UUID, quantity int32) error {
	if quantity < 1 {
		return validation.Invalid{Problems: []validation.Problem{{Field: "quantity", Code: "positive", Message: "Quantity must be positive."}}}
	}
	err := s.db.Write(ctx, func(q *store.Queries) error {
		_, err := q.ReserveListingInventory(ctx, store.ReserveListingInventoryParams{ID: listingID, Quantity: quantity})
		return err
	})
	if pg.IsNotFound(err) {
		return ErrInventoryUnavailable
	}
	return err
}

func (s *Service) validateReferences(ctx context.Context, sellerUserID uuid.UUID, draft Draft) error {
	seller, err := s.db.Read().SellerExists(ctx, sellerUserID)
	if err != nil {
		return fmt.Errorf("check seller capability: %w", err)
	}
	if !seller {
		return ErrNotSeller
	}
	if _, err := s.db.Read().FetchActiveCategory(ctx, draft.CategoryID); err != nil {
		if pg.IsNotFound(err) {
			return validation.Invalid{Problems: []validation.Problem{{Field: "category_id", Code: "unknown", Message: "Choose an active category."}}}
		}
		return err
	}
	mediaRows, err := s.db.Read().FetchOwnedMediaAssets(ctx, store.FetchOwnedMediaAssetsParams{OwnerUserID: sellerUserID, Ids: draft.MediaIDs})
	if err != nil {
		return fmt.Errorf("check listing media: %w", err)
	}
	if len(mediaRows) != len(draft.MediaIDs) {
		return validation.Invalid{Problems: []validation.Problem{{Field: "media_ids", Code: "ownership", Message: "One or more photos are unavailable."}}}
	}
	definitions, err := s.db.Read().ListCategoryAttributeDefinitions(ctx, draft.CategoryID)
	if err != nil {
		return err
	}
	known := map[string]store.ListCategoryAttributeDefinitionsRow{}
	for _, definition := range definitions {
		known[definition.Key] = definition
	}
	for key, value := range draft.Attributes {
		definition, ok := known[key]
		allowedScope := len(draft.Variants) == 0 || definition.ValueScope == string(AttributeScopeProduct)
		if !ok || !allowedScope || !validAttributeValue(definition.ValueKind, value) {
			return validation.Invalid{Problems: []validation.Problem{{Field: "attributes." + key, Code: "invalid", Message: "This attribute value is not valid for the category."}}}
		}
	}
	for index, variant := range draft.Variants {
		for key, value := range variant.Attributes {
			definition, ok := known[key]
			if !ok || definition.ValueScope != string(AttributeScopeVariant) || !validAttributeValue(definition.ValueKind, value) {
				field := fmt.Sprintf("variants.%d.attributes.%s", index, key)
				return validation.Invalid{Problems: []validation.Problem{{Field: field, Code: "invalid", Message: "This option value is not valid for the category."}}}
			}
		}
	}
	return nil
}

func (s *Service) validateSubmission(ctx context.Context, item Item) error {
	if err := validateForSubmission(item); err != nil {
		return err
	}
	definitions, err := s.db.Read().ListCategoryAttributeDefinitions(ctx, item.CategoryID)
	if err != nil {
		return err
	}
	productPresent := map[string]bool{}
	for _, attribute := range item.Attributes {
		productPresent[attribute.Key] = true
	}
	var problems []validation.Problem
	for _, definition := range definitions {
		if !definition.Required {
			continue
		}
		if definition.ValueScope == string(AttributeScopeProduct) && !productPresent[definition.Key] {
			problems = append(problems, validation.Problem{Field: "attributes." + definition.Key, Code: "required", Message: definition.LabelEn + " is required."})
		}
		if definition.ValueScope == string(AttributeScopeVariant) {
			for index, variant := range item.Variants {
				present := false
				for _, attribute := range variant.Attributes {
					present = present || attribute.Key == definition.Key
				}
				if !present {
					field := fmt.Sprintf("variants.%d.attributes.%s", index, definition.Key)
					problems = append(problems, validation.Problem{Field: field, Code: "required", Message: definition.LabelEn + " is required for every option."})
				}
			}
		}
	}
	return validation.InvalidIfAny(problems...)
}

func replaceDetails(
	ctx context.Context,
	q *store.Queries,
	productTypeID, productID, listingID uuid.UUID,
	draft Draft,
	current []store.ListLockedListingVariantOffersRow,
) error {
	if err := q.DeleteProductAttributeValues(ctx, productID); err != nil {
		return err
	}
	definitions, err := q.ListCategoryAttributeDefinitions(ctx, draft.CategoryID)
	if err != nil {
		return err
	}
	scopes := make(map[string]AttributeScope, len(definitions))
	for _, definition := range definitions {
		scopes[definition.Key] = AttributeScope(definition.ValueScope)
	}
	keys := make([]string, 0, len(draft.Attributes))
	for key := range draft.Attributes {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if scopes[key] == AttributeScopeProduct {
			if err := q.InsertProductAttributeValue(ctx, store.InsertProductAttributeValueParams{
				ProductID: productID, ProductTypeID: productTypeID,
				AttributeKey: key, Value: draft.Attributes[key],
			}); err != nil {
				return err
			}
		}
	}
	if err := syncVariants(ctx, q, productTypeID, productID, listingID, draft, current); err != nil {
		return err
	}
	if err := q.DeleteListingMedia(ctx, listingID); err != nil {
		return err
	}
	for index, mediaID := range draft.MediaIDs {
		if err := q.InsertListingMedia(ctx, store.InsertListingMediaParams{ListingID: listingID, MediaID: mediaID, SortOrder: int32(index), AltText: draft.Title}); err != nil {
			return err
		}
	}
	return nil
}

func syncVariants(
	ctx context.Context,
	q *store.Queries,
	productTypeID, productID, listingID uuid.UUID,
	draft Draft,
	current []store.ListLockedListingVariantOffersRow,
) error {
	variants := effectiveVariants(draft)
	if len(draft.Variants) == 0 && len(current) == 1 {
		variants[0].ID = current[0].VariantID
	}
	currentByID := make(map[uuid.UUID]store.ListLockedListingVariantOffersRow, len(current))
	for _, offer := range current {
		currentByID[offer.VariantID] = offer
	}
	retained := make(map[uuid.UUID]bool, len(variants))
	for index, variant := range variants {
		if variant.ID == uuid.Nil {
			continue
		}
		offer, ok := currentByID[variant.ID]
		if !ok {
			field := fmt.Sprintf("variants.%d.id", index)
			return validation.Invalid{Problems: []validation.Problem{{Field: field, Code: "unknown", Message: "That option no longer belongs to this listing."}}}
		}
		if variant.Quantity < offer.QuantityReserved {
			field := fmt.Sprintf("variants.%d.quantity", index)
			return validation.Invalid{Problems: []validation.Problem{{Field: field, Code: "reserved", Message: "Stock cannot be lower than units already reserved."}}}
		}
		retained[variant.ID] = true
	}
	for _, offer := range current {
		if retained[offer.VariantID] {
			continue
		}
		if offer.QuantityReserved > 0 {
			return validation.Invalid{Problems: []validation.Problem{{Field: "variants", Code: "reserved", Message: "An option with reserved units cannot be removed."}}}
		}
		if err := q.DeleteListingVariantOffer(ctx, store.DeleteListingVariantOfferParams{ListingID: listingID, VariantID: offer.VariantID}); err != nil {
			return err
		}
		if err := q.DeleteVariantAttributeValues(ctx, offer.VariantID); err != nil {
			return err
		}
		if err := q.DeleteProductVariant(ctx, store.DeleteProductVariantParams{ID: offer.VariantID, ProductID: productID}); err != nil {
			return err
		}
	}
	if err := q.ClearDefaultProductVariant(ctx, productID); err != nil {
		return err
	}
	for index, input := range variants {
		variantID := input.ID
		reserved := int32(0)
		if existing, ok := currentByID[variantID]; ok {
			reserved = existing.QuantityReserved
			if _, err := q.UpdateProductVariant(ctx, store.UpdateProductVariantParams{
				Name: input.Name, IsDefault: index == 0, SortOrder: int32(index * 10),
				ID: variantID, ProductID: productID,
			}); err != nil {
				return err
			}
			if _, err := q.UpdateListingVariantOffer(ctx, store.UpdateListingVariantOfferParams{
				PricePkr: input.PricePKR, InventoryMode: string(input.InventoryMode),
				QuantityTotal: input.Quantity, QuantityAvailable: input.Quantity - reserved,
				ListingID: listingID, VariantID: variantID,
			}); err != nil {
				return err
			}
		} else {
			created, err := q.InsertProductVariant(ctx, store.InsertProductVariantParams{
				ProductID: productID, Name: input.Name, IsDefault: index == 0, SortOrder: int32(index * 10),
			})
			if err != nil {
				return err
			}
			variantID = created.ID
			if _, err := q.InsertListingVariantOffer(ctx, store.InsertListingVariantOfferParams{
				ListingID: listingID, ProductID: productID, VariantID: variantID,
				PricePkr: input.PricePKR, InventoryMode: string(input.InventoryMode),
				QuantityTotal: input.Quantity, QuantityAvailable: input.Quantity,
			}); err != nil {
				return err
			}
		}
		if err := replaceVariantAttributes(ctx, q, productTypeID, variantID, input.Attributes); err != nil {
			return err
		}
	}
	return nil
}

func replaceVariantAttributes(
	ctx context.Context,
	q *store.Queries,
	productTypeID, variantID uuid.UUID,
	attributes map[string]json.RawMessage,
) error {
	if err := q.DeleteVariantAttributeValues(ctx, variantID); err != nil {
		return err
	}
	keys := make([]string, 0, len(attributes))
	for key := range attributes {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if err := q.InsertVariantAttributeValue(ctx, store.InsertVariantAttributeValueParams{
			VariantID: variantID, ProductTypeID: productTypeID,
			AttributeKey: key, Value: attributes[key],
		}); err != nil {
			return err
		}
	}
	return nil
}

func effectiveVariants(draft Draft) []VariantDraft {
	if len(draft.Variants) > 0 {
		return append([]VariantDraft(nil), draft.Variants...)
	}
	return []VariantDraft{{
		Name: "", InventoryMode: draft.InventoryMode, Quantity: draft.Quantity,
		PricePKR: draft.PricePKR, Attributes: draft.Attributes,
	}}
}

func itemFrom(row store.FetchOwnedListingRow) Item {
	return Item{
		ID: row.ID, ProductID: row.ProductID, VariantID: row.VariantID, ProductTypeID: row.ProductTypeID,
		CategoryID: row.CategoryID, CategorySlug: row.CategorySlug, CategoryNameEn: row.CategoryNameEn,
		Kind: Kind(row.Kind), InventoryMode: InventoryMode(row.InventoryMode), QuantityTotal: row.QuantityTotal,
		QuantityAvailable: row.QuantityAvailable, QuantityReserved: row.QuantityReserved, Status: Status(row.Status),
		Title: row.Title, Description: row.Description, Flaws: row.Flaws, Condition: Condition(row.ConditionGrade),
		PricePKR: row.PricePkr, City: row.City, CodEnabled: row.CodEnabled, ModerationNote: row.ModerationNote, Version: row.Version,
		CreatedAt: row.CreatedAt.Time, UpdatedAt: row.UpdatedAt.Time,
	}
}

func publicItemFrom(row store.FetchPublicListingRow) Item {
	handle := ""
	if row.SellerHandle != nil {
		handle = *row.SellerHandle
	}
	return Item{
		ID: row.ID, ProductID: row.ProductID, VariantID: row.VariantID, ProductTypeID: row.ProductTypeID,
		CategoryID: row.CategoryID, CategorySlug: row.CategorySlug, CategoryNameEn: row.CategoryNameEn,
		Kind: Kind(row.Kind), InventoryMode: InventoryMode(row.InventoryMode), QuantityTotal: row.QuantityTotal,
		QuantityAvailable: row.QuantityAvailable, QuantityReserved: row.QuantityReserved, Status: Status(row.Status),
		Title: row.Title, Description: row.Description, Flaws: row.Flaws, Condition: Condition(row.ConditionGrade),
		PricePKR: row.PricePkr, City: row.City, CodEnabled: row.CodEnabled, ModerationNote: nil, Version: row.Version,
		CreatedAt: row.CreatedAt.Time, UpdatedAt: row.UpdatedAt.Time,
		Seller: &PublicSeller{
			UserID: row.SellerUserID, Handle: handle, Kind: row.SellerKind,
			StorefrontName: row.SellerStorefrontName, JoinedAt: row.SellerJoinedAt.Time,
		},
	}
}

func transition(from Status, action Action) (Status, bool) {
	var to Status
	var allowed bool
	switch action {
	case ActionSubmit:
		to, allowed = StatusPendingModeration, from == StatusDraft || from == StatusRejected
	case ActionPause:
		to, allowed = StatusPaused, from == StatusPublished
	case ActionResume:
		to, allowed = StatusPendingModeration, from == StatusPaused
	case ActionMarkSold:
		to, allowed = StatusSold, from == StatusPublished || from == StatusReserved
	case ActionArchive:
		to, allowed = StatusArchived, from == StatusDraft || from == StatusRejected || from == StatusPaused || from == StatusPublished
	default:
		return "", false
	}
	if !allowed {
		return "", false
	}
	return to, true
}

func validAttributeValue(kind string, raw json.RawMessage) bool {
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.UseNumber()
	var value any
	if decoder.Decode(&value) != nil {
		return false
	}
	switch kind {
	case "text":
		text, ok := value.(string)
		return ok && strings.TrimSpace(text) != ""
	case "integer", "decimal":
		_, ok := value.(json.Number)
		return ok
	case "boolean":
		_, ok := value.(bool)
		return ok
	case "text_list":
		values, ok := value.([]any)
		return ok && len(values) > 0
	default:
		return false
	}
}
