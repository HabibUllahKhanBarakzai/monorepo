package httpapi

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/prelovedpk/preloved/apps/api/internal/listing"
	"github.com/prelovedpk/preloved/apps/api/internal/media"
	"github.com/prelovedpk/preloved/apps/api/internal/validation"
)

func (s *Server) uploadListingImage(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, media.MaxListingImageBytes+1<<20)
	if err := r.ParseMultipartForm(media.MaxListingImageBytes + 1<<20); err != nil {
		s.fail(w, r, validation.Invalid{Problems: []validation.Problem{{Field: "file", Code: "malformed", Message: "The image could not be read."}}})
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		s.fail(w, r, validation.Invalid{Problems: []validation.Problem{{Field: "file", Code: "required", Message: "Choose an image."}}})
		return
	}
	defer func() { _ = file.Close() }()
	asset, err := s.media.UploadListingImage(r.Context(), userIDFrom(r.Context()), media.UploadInput{
		Filename: header.Filename, ContentType: header.Header.Get("Content-Type"), Size: header.Size, Body: file,
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, mediaAssetFrom(asset))
}

func (s *Server) listListingCategories(w http.ResponseWriter, r *http.Request) {
	categories, err := s.listings.Categories(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	body := make([]listingCategoryBody, 0, len(categories))
	for _, category := range categories {
		item := listingCategoryBody{ID: category.ID.String(), Slug: category.Slug, NameEn: category.NameEn, NameUr: category.NameUr, Fields: []attributeDefinitionBody{}}
		for _, field := range category.Fields {
			item.Fields = append(item.Fields, attributeDefinitionBody{
				Key: field.Key, LabelEn: field.LabelEn, LabelUr: field.LabelUr,
				ValueKind: field.ValueKind, Unit: field.Unit,
				Scope: string(field.Scope), Required: field.Required,
			})
		}
		body = append(body, item)
	}
	writeJSON(w, http.StatusOK, map[string]any{"categories": body})
}

func (s *Server) createListing(w http.ResponseWriter, r *http.Request) {
	body, err := decode[listingDraftBody](r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	draft, err := draftFrom(body)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	item, err := s.listings.Create(r.Context(), userIDFrom(r.Context()), draft)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, listingFrom(item))
}

func (s *Server) updateOwnedListing(w http.ResponseWriter, r *http.Request) {
	listingID, ok := parseListingID(w, r, s)
	if !ok {
		return
	}
	body, err := decode[listingDraftBody](r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	draft, err := draftFrom(body)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	item, err := s.listings.Update(r.Context(), userIDFrom(r.Context()), listingID, listing.Update{Draft: draft, ExpectedVersion: body.ExpectedVersion})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, listingFrom(item))
}

func (s *Server) fetchOwnedListing(w http.ResponseWriter, r *http.Request) {
	listingID, ok := parseListingID(w, r, s)
	if !ok {
		return
	}
	item, err := s.listings.FetchOwned(r.Context(), userIDFrom(r.Context()), listingID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, listingFrom(item))
}

func (s *Server) fetchPublicListing(w http.ResponseWriter, r *http.Request) {
	listingID, ok := parseListingID(w, r, s)
	if !ok {
		return
	}
	item, err := s.listings.FetchPublic(r.Context(), listingID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, listingFrom(item))
}

func (s *Server) listOwnedListings(w http.ResponseWriter, r *http.Request) {
	items, err := s.listings.ListOwned(r.Context(), userIDFrom(r.Context()))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	body := make([]listingSummaryBody, 0, len(items))
	for _, item := range items {
		body = append(body, listingSummaryBody{
			ID: item.ID.String(), CategoryNameEn: item.CategoryNameEn, InventoryMode: string(item.InventoryMode),
			QuantityAvailable: item.QuantityAvailable, QuantityTotal: item.QuantityTotal, Status: string(item.Status),
			Title: item.Title, PricePaisa: item.PricePaisa, Version: item.Version, CoverURL: item.CoverURL, UpdatedAt: rfc3339(item.UpdatedAt),
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"listings": body})
}

func (s *Server) actOnListing(w http.ResponseWriter, r *http.Request) {
	listingID, ok := parseListingID(w, r, s)
	if !ok {
		return
	}
	body, err := decode[listingActionBody](r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	item, err := s.listings.Act(r.Context(), userIDFrom(r.Context()), listingID, listing.Action(strings.TrimSpace(body.Action)))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, listingFrom(item))
}

func draftFrom(body listingDraftBody) (listing.Draft, error) {
	categoryID, err := uuid.Parse(body.CategoryID)
	if err != nil {
		return listing.Draft{}, malformedID("category_id")
	}
	mediaIDs := make([]uuid.UUID, 0, len(body.MediaIDs))
	for _, raw := range body.MediaIDs {
		id, err := uuid.Parse(raw)
		if err != nil {
			return listing.Draft{}, malformedID("media_ids")
		}
		mediaIDs = append(mediaIDs, id)
	}
	variants := make([]listing.VariantDraft, 0, len(body.Variants))
	for _, input := range body.Variants {
		variantID := uuid.Nil
		if input.ID != "" {
			variantID, err = uuid.Parse(input.ID)
			if err != nil {
				return listing.Draft{}, malformedID("variants.id")
			}
		}
		variants = append(variants, listing.VariantDraft{
			ID: variantID, Name: input.Name, InventoryMode: listing.InventoryMode(input.InventoryMode),
			Quantity: input.Quantity, PricePaisa: input.PricePaisa, Attributes: input.Attributes,
		})
	}
	return listing.Draft{
		CategoryID: categoryID, Kind: listing.Kind(body.Kind), InventoryMode: listing.InventoryMode(body.InventoryMode),
		Quantity: body.Quantity, Title: body.Title, Description: body.Description, Flaws: body.Flaws,
		Condition: listing.Condition(body.Condition), PricePaisa: body.PricePaisa, City: body.City,
		MediaIDs: mediaIDs, Attributes: body.Attributes, Variants: variants,
	}, nil
}

func parseListingID(w http.ResponseWriter, r *http.Request, s *Server) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, "listingID"))
	if err != nil {
		s.fail(w, r, malformedID("listing_id"))
		return uuid.Nil, false
	}
	return id, true
}

func malformedID(field string) error {
	return validation.Invalid{Problems: []validation.Problem{{Field: field, Code: "malformed", Message: fmt.Sprintf("%s is not valid.", field)}}}
}
