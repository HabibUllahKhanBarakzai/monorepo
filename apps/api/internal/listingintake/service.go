package listingintake

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/prelovedpk/preloved/apps/api/internal/clock"
	"github.com/prelovedpk/preloved/apps/api/internal/geo"
	"github.com/prelovedpk/preloved/apps/api/internal/listingprice"
	"github.com/prelovedpk/preloved/apps/api/internal/pg"
	"github.com/prelovedpk/preloved/apps/api/internal/store"
	"github.com/prelovedpk/preloved/apps/api/internal/validation"
)

const maxSellerMessageLength = 4_000
const maxMediaPerTurn = 8

type URLResolver interface {
	PublicURL(objectKey string) string
}

type Service struct {
	db        *pg.DB
	resolver  URLResolver
	extractor Extractor
	clock     clock.Clock
	timeout   time.Duration
}

func NewService(db *pg.DB, resolver URLResolver, extractor Extractor, currentTime clock.Clock, timeout time.Duration) *Service {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	return &Service{db: db, resolver: resolver, extractor: extractor, clock: currentTime, timeout: timeout}
}

func (s *Service) CreateSession(ctx context.Context, sellerUserID, categoryID uuid.UUID) (Session, error) {
	seller, err := s.db.Read().SellerExists(ctx, sellerUserID)
	if err != nil {
		return Session{}, fmt.Errorf("check seller capability: %w", err)
	}
	if !seller {
		return Session{}, ErrNotSeller
	}
	if _, err := s.db.Read().FetchActiveCategory(ctx, categoryID); err != nil {
		if pg.IsNotFound(err) {
			return Session{}, validation.Invalid{Problems: []validation.Problem{{Field: "category_id", Code: "unknown", Message: "Choose an active category."}}}
		}
		return Session{}, fmt.Errorf("fetch listing category: %w", err)
	}

	var row store.ListingIntakeSession
	err = s.db.Write(ctx, func(q *store.Queries) error {
		created, createErr := q.CreateListingIntakeSession(ctx, store.CreateListingIntakeSessionParams{
			SellerUserID: sellerUserID,
			CategoryID:   categoryID,
		})
		row = created
		return createErr
	})
	if err != nil {
		return Session{}, fmt.Errorf("create listing intake session: %w", err)
	}
	definitions, err := s.fieldDefinitions(ctx, s.db.Read(), categoryID)
	if err != nil {
		return Session{}, err
	}
	return sessionFrom(row, definitions)
}

func (s *Service) FetchSession(ctx context.Context, sellerUserID, sessionID uuid.UUID) (Session, error) {
	queries := s.db.Read()
	row, err := queries.FetchOwnedListingIntakeSession(ctx, store.FetchOwnedListingIntakeSessionParams{
		ID: sessionID, SellerUserID: sellerUserID,
	})
	if err != nil {
		if pg.IsNotFound(err) {
			return Session{}, ErrNotFound
		}
		return Session{}, fmt.Errorf("fetch listing intake session: %w", err)
	}
	definitions, err := s.fieldDefinitions(ctx, queries, row.CategoryID)
	if err != nil {
		return Session{}, err
	}
	session, err := sessionFrom(row, definitions)
	if err != nil {
		return Session{}, err
	}
	turns, err := queries.ListCompletedOwnedListingIntakeTurns(ctx, store.ListCompletedOwnedListingIntakeTurnsParams{
		SessionID: sessionID, SellerUserID: sellerUserID,
	})
	if err != nil {
		return Session{}, fmt.Errorf("list listing intake history: %w", err)
	}
	session.History, err = historyFrom(turns)
	if err != nil {
		return Session{}, err
	}
	return session, nil
}

func (s *Service) ProcessTurn(ctx context.Context, sellerUserID, sessionID uuid.UUID, input TurnInput) (TurnResult, error) {
	input, err := normalizeAndValidateTurn(input)
	if err != nil {
		return TurnResult{}, err
	}
	prepared, replay, err := s.prepareTurn(ctx, sellerUserID, sessionID, input)
	if err != nil {
		return TurnResult{}, err
	}
	if replay != nil {
		return *replay, nil
	}
	if directlyAnswersRequestedField(prepared.request) {
		return s.completeTurn(ctx, sellerUserID, prepared, ExtractionResult{Patches: []ExtractedPatch{}})
	}

	modelContext, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	extraction, extractionErr := s.extractor.Extract(modelContext, prepared.request)
	if extractionErr != nil {
		requestedField := ""
		if prepared.request.RequestedField != nil {
			requestedField = prepared.request.RequestedField.Key
		}
		slog.ErrorContext(ctx, "listing extraction failed",
			"session_id", prepared.request.SessionID,
			"turn_seq", prepared.request.TurnSeq,
			"requested_field", requestedField,
			"error", extractionErr,
		)
		return s.failTurn(ctx, sellerUserID, prepared, "listing_extraction_failed")
	}
	return s.completeTurn(ctx, sellerUserID, prepared, extraction)
}

func directlyAnswersRequestedField(request ExtractionRequest) bool {
	if request.RequestedField == nil || request.SellerText == nil {
		return false
	}
	if needsBroadExtraction(request) {
		return false
	}
	text := strings.TrimSpace(*request.SellerText)
	if text == "" || strings.ContainsAny(text, "?؟") {
		return false
	}
	if isMissingAnswer(text) {
		return true
	}
	value, ok := directAnswerValue(*request.RequestedField, text)
	return ok && valueMatches(*request.RequestedField, value)
}

func needsBroadExtraction(request ExtractionRequest) bool {
	if request.RequestedField == nil || request.SellerText == nil {
		return false
	}
	if request.RequestedField.Key == "title" || request.RequestedField.Key == "description" {
		return true
	}
	text := " " + strings.ToLower(strings.TrimSpace(*request.SellerText)) + " "
	return strings.ContainsAny(text, ",;") || strings.Contains(text, " and ") ||
		strings.Contains(text, " with ") || strings.Contains(text, " from ")
}

type preparedTurn struct {
	request        ExtractionRequest
	basedOnVersion int32
}

func (s *Service) prepareTurn(
	ctx context.Context,
	sellerUserID, sessionID uuid.UUID,
	input TurnInput,
) (preparedTurn, *TurnResult, error) {
	var prepared preparedTurn
	var replay *TurnResult
	err := s.db.Write(ctx, func(q *store.Queries) error {
		session, err := q.LockOwnedListingIntakeSession(ctx, store.LockOwnedListingIntakeSessionParams{
			ID: sessionID, SellerUserID: sellerUserID,
		})
		if err != nil {
			if pg.IsNotFound(err) {
				return ErrNotFound
			}
			return err
		}

		existing, err := q.FetchListingIntakeTurn(ctx, store.FetchListingIntakeTurnParams{SessionID: sessionID, TurnSeq: input.TurnSeq})
		if err == nil {
			if !sameTurn(existing, input) {
				return ErrTurnConflict
			}
			switch existing.Status {
			case "completed":
				var result TurnResult
				if err := decodeStrictJSON(existing.Result, &result); err != nil {
					return fmt.Errorf("decode stored listing intake result: %w", err)
				}
				replay = &result
				return nil
			case "failed":
				if session.StateVersion != existing.BasedOnVersion || session.NextTurnSeq != input.TurnSeq {
					return ErrTurnConflict
				}
				if _, err := q.RestartFailedListingIntakeTurn(ctx, store.RestartFailedListingIntakeTurnParams{SessionID: sessionID, TurnSeq: input.TurnSeq}); err != nil {
					return err
				}
				if err := decodeStrictJSON(existing.RequestSnapshot, &prepared.request); err != nil {
					return fmt.Errorf("decode stored extraction request: %w", err)
				}
				prepared.basedOnVersion = existing.BasedOnVersion
				return nil
			case "pending":
				staleBefore := s.clock.Now().Add(-2 * s.timeout)
				if session.StateVersion == existing.BasedOnVersion && session.NextTurnSeq == input.TurnSeq && existing.StartedAt.Time.Before(staleBefore) {
					if _, err := q.RestartStaleListingIntakeTurn(ctx, store.RestartStaleListingIntakeTurnParams{
						SessionID: sessionID, TurnSeq: input.TurnSeq,
						StaleBefore: pgtype.Timestamptz{Time: staleBefore, Valid: true},
					}); err != nil {
						return err
					}
					if err := decodeStrictJSON(existing.RequestSnapshot, &prepared.request); err != nil {
						return fmt.Errorf("decode stale extraction request: %w", err)
					}
					prepared.basedOnVersion = existing.BasedOnVersion
					return nil
				}
				return ErrTurnInProgress
			default:
				return ErrTurnConflict
			}
		}
		if !pg.IsNotFound(err) {
			return err
		}
		if input.TurnSeq != session.NextTurnSeq {
			return ErrTurnConflict
		}

		definitions, err := s.fieldDefinitions(ctx, q, session.CategoryID)
		if err != nil {
			return err
		}
		fields, err := decodeFields(session.Fields)
		if err != nil {
			return err
		}
		if err := confirmFields(fields, definitions, input.ConfirmFields); err != nil {
			return err
		}
		var requestedField *FieldDefinition
		if input.TurnSeq > 1 {
			if question := nextQuestion(definitions, fields); question != nil {
				definition := definitionsByKey(definitions)[question.Field]
				requestedField = &definition
			}
		}
		media, err := s.resolveMedia(ctx, q, sellerUserID, input.MediaIDs)
		if err != nil {
			return err
		}
		fieldsJSON, err := json.Marshal(fields)
		if err != nil {
			return err
		}
		updated, err := q.PrepareListingIntakeSession(ctx, store.PrepareListingIntakeSessionParams{
			Fields: fieldsJSON, ID: sessionID, SellerUserID: sellerUserID,
			ExpectedVersion: session.StateVersion, ExpectedTurnSeq: input.TurnSeq,
		})
		if err != nil {
			return ErrTurnConflict
		}
		prepared = preparedTurn{
			basedOnVersion: updated.StateVersion,
			request: ExtractionRequest{
				SessionID: sessionID, TurnSeq: input.TurnSeq, MessageID: input.MessageID,
				SellerText: input.Text, Media: media, FieldDefinitions: definitions,
				RequestedField: requestedField, CurrentFields: fields,
			},
		}
		snapshot, err := json.Marshal(prepared.request)
		if err != nil {
			return err
		}
		_, err = q.InsertListingIntakeTurn(ctx, store.InsertListingIntakeTurnParams{
			SessionID: sessionID, TurnSeq: input.TurnSeq, MessageID: input.MessageID,
			SellerText: input.Text, MediaIds: input.MediaIDs, ConfirmFields: input.ConfirmFields,
			BasedOnVersion: updated.StateVersion, RequestSnapshot: snapshot,
		})
		if pg.IsUniqueViolation(err, "") {
			return ErrTurnConflict
		}
		return err
	})
	if err != nil {
		return preparedTurn{}, nil, err
	}
	return prepared, replay, nil
}

func (s *Service) completeTurn(ctx context.Context, sellerUserID uuid.UUID, prepared preparedTurn, extraction ExtractionResult) (TurnResult, error) {
	fields := cloneFields(prepared.request.CurrentFields)
	patches := acceptPatches(prepared.request, fields, extraction.Patches)
	question := nextQuestion(prepared.request.FieldDefinitions, fields)
	result := TurnResult{
		SessionID:      prepared.request.SessionID,
		TurnSeq:        prepared.request.TurnSeq,
		NextTurnSeq:    prepared.request.TurnSeq + 1,
		StateVersion:   prepared.basedOnVersion + 1,
		Fields:         fields,
		Patches:        patches,
		NextQuestion:   question,
		ReadyForReview: question == nil,
		Degraded:       false,
	}
	resultJSON, err := json.Marshal(result)
	if err != nil {
		return TurnResult{}, err
	}
	fieldsJSON, err := json.Marshal(fields)
	if err != nil {
		return TurnResult{}, err
	}
	status := "active"
	if result.ReadyForReview {
		status = "ready"
	}
	err = s.db.Write(ctx, func(q *store.Queries) error {
		session, err := q.LockOwnedListingIntakeSession(ctx, store.LockOwnedListingIntakeSessionParams{
			ID: prepared.request.SessionID, SellerUserID: sellerUserID,
		})
		if err != nil || session.StateVersion != prepared.basedOnVersion || session.NextTurnSeq != prepared.request.TurnSeq {
			return ErrTurnConflict
		}
		if _, err := q.CompleteListingIntakeSessionTurn(ctx, store.CompleteListingIntakeSessionTurnParams{
			Fields: fieldsJSON, Status: status, ID: session.ID, SellerUserID: sellerUserID,
			ExpectedVersion: prepared.basedOnVersion, ExpectedTurnSeq: prepared.request.TurnSeq,
		}); err != nil {
			return ErrTurnConflict
		}
		_, err = q.CompleteListingIntakeTurn(ctx, store.CompleteListingIntakeTurnParams{
			Result: resultJSON, SessionID: session.ID, TurnSeq: prepared.request.TurnSeq,
		})
		return err
	})
	if err != nil {
		return TurnResult{}, err
	}
	return result, nil
}

func (s *Service) failTurn(ctx context.Context, sellerUserID uuid.UUID, prepared preparedTurn, code string) (TurnResult, error) {
	question := nextQuestion(prepared.request.FieldDefinitions, prepared.request.CurrentFields)
	result := TurnResult{
		SessionID: prepared.request.SessionID, TurnSeq: prepared.request.TurnSeq,
		NextTurnSeq:  prepared.request.TurnSeq,
		StateVersion: prepared.basedOnVersion, Fields: prepared.request.CurrentFields,
		Patches: []Patch{}, NextQuestion: question, ReadyForReview: question == nil,
		Degraded: true, ErrorCode: &code,
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		return TurnResult{}, err
	}
	err = s.db.Write(ctx, func(q *store.Queries) error {
		session, err := q.LockOwnedListingIntakeSession(ctx, store.LockOwnedListingIntakeSessionParams{
			ID: prepared.request.SessionID, SellerUserID: sellerUserID,
		})
		if err != nil || session.StateVersion != prepared.basedOnVersion || session.NextTurnSeq != prepared.request.TurnSeq {
			return ErrTurnConflict
		}
		_, err = q.FailListingIntakeTurn(ctx, store.FailListingIntakeTurnParams{
			Result: encoded, ErrorCode: &code, SessionID: session.ID, TurnSeq: prepared.request.TurnSeq,
		})
		return err
	})
	if err != nil {
		return TurnResult{}, err
	}
	return result, nil
}

func (s *Service) fieldDefinitions(ctx context.Context, q *store.Queries, categoryID uuid.UUID) ([]FieldDefinition, error) {
	cities := make([]string, 0, len(geo.Cities))
	for _, city := range geo.Cities {
		cities = append(cities, city.Code)
	}
	definitions := []FieldDefinition{
		{Key: "title", Question: "What should the listing title be?", ValueType: ValueText, Required: true, AllowedValues: []string{}},
		{Key: "description", Question: "Please describe the item, including its important details.", ValueType: ValueText, Required: true, AllowedValues: []string{}},
		{Key: "condition", Question: "What condition is the item in?", ValueType: ValueText, Required: true, AllowedValues: []string{"new_with_tags", "like_new", "good", "fair"}},
		{Key: "price_pkr", Question: "What price would you like in PKR?", ValueType: ValuePositiveInteger, Required: true, AllowedValues: []string{}},
		{Key: "city", Question: "Which city will you ship from?", ValueType: ValueText, Required: true, AllowedValues: cities},
		{Key: "flaws", Question: "Does the item have any flaws?", ValueType: ValueText, Required: false, AllowedValues: []string{}},
	}
	rows, err := q.ListCategoryAttributeDefinitions(ctx, categoryID)
	if err != nil {
		return nil, fmt.Errorf("list intake category fields: %w", err)
	}
	for _, row := range rows {
		var allowed []string
		if err := json.Unmarshal(row.AllowedValues, &allowed); err != nil {
			return nil, fmt.Errorf("decode allowed values for %s: %w", row.Key, err)
		}
		definitions = append(definitions, FieldDefinition{
			Key: row.Key, Question: row.Question, ValueType: attributeValueType(row.ValueKind),
			Required: row.Required, AllowedValues: allowed,
		})
	}
	return definitions, nil
}

func (s *Service) resolveMedia(ctx context.Context, q *store.Queries, sellerUserID uuid.UUID, ids []uuid.UUID) ([]Media, error) {
	if len(ids) == 0 {
		return []Media{}, nil
	}
	rows, err := q.FetchOwnedMediaAssets(ctx, store.FetchOwnedMediaAssetsParams{OwnerUserID: sellerUserID, Ids: ids})
	if err != nil {
		return nil, fmt.Errorf("fetch intake media: %w", err)
	}
	byID := make(map[uuid.UUID]store.MediaAsset, len(rows))
	for _, row := range rows {
		byID[row.ID] = row
	}
	media := make([]Media, 0, len(ids))
	for _, id := range ids {
		row, ok := byID[id]
		if !ok {
			return nil, validation.Invalid{Problems: []validation.Problem{{Field: "media_ids", Code: "ownership", Message: "One or more photos are unavailable."}}}
		}
		media = append(media, Media{ID: id, URL: s.resolver.PublicURL(row.ObjectKey)})
	}
	return media, nil
}

func sessionFrom(row store.ListingIntakeSession, definitions []FieldDefinition) (Session, error) {
	fields, err := decodeFields(row.Fields)
	if err != nil {
		return Session{}, err
	}
	return Session{
		ID: row.ID, CategoryID: row.CategoryID, Fields: fields,
		StateVersion: row.StateVersion, NextTurnSeq: row.NextTurnSeq, Status: row.Status,
		NextQuestion: nextQuestion(definitions, fields), History: []HistoryEntry{},
		CreatedAt: row.CreatedAt.Time, UpdatedAt: row.UpdatedAt.Time,
	}, nil
}

func historyFrom(rows []store.ListingIntakeTurn) ([]HistoryEntry, error) {
	history := make([]HistoryEntry, 0, len(rows))
	for _, row := range rows {
		var result TurnResult
		if err := decodeStrictJSON(row.Result, &result); err != nil {
			return nil, fmt.Errorf("decode listing intake history turn %d: %w", row.TurnSeq, err)
		}
		history = append(history, HistoryEntry{
			MessageID: row.MessageID, SellerText: row.SellerText,
			NextQuestion: result.NextQuestion, ReadyForReview: result.ReadyForReview,
		})
	}
	return history, nil
}

func normalizeAndValidateTurn(input TurnInput) (TurnInput, error) {
	if input.Text != nil {
		trimmed := strings.TrimSpace(*input.Text)
		if trimmed == "" {
			input.Text = nil
		} else {
			input.Text = &trimmed
		}
	}
	var problems []validation.Problem
	if input.TurnSeq < 1 {
		problems = append(problems, validation.Problem{Field: "turn_seq", Code: "positive", Message: "Turn sequence must be positive."})
	}
	if input.MessageID == uuid.Nil {
		problems = append(problems, validation.Problem{Field: "message_id", Code: "required", Message: "Message ID is required."})
	}
	if input.Text == nil && len(input.MediaIDs) == 0 {
		problems = append(problems, validation.Problem{Field: "message", Code: "required", Message: "Enter a message or add a photo."})
	}
	if input.Text != nil && len(*input.Text) > maxSellerMessageLength {
		problems = append(problems, validation.Problem{Field: "text", Code: "maximum", Message: "Keep the message under 4,000 characters."})
	}
	if len(input.MediaIDs) > maxMediaPerTurn {
		problems = append(problems, validation.Problem{Field: "media_ids", Code: "maximum", Message: "Add at most 8 photos per message."})
	}
	if hasDuplicates(input.MediaIDs) {
		problems = append(problems, validation.Problem{Field: "media_ids", Code: "duplicate", Message: "Each photo can only appear once."})
	}
	if hasDuplicates(input.ConfirmFields) {
		problems = append(problems, validation.Problem{Field: "confirm_fields", Code: "duplicate", Message: "Each field can only be confirmed once per turn."})
	}
	return input, validation.InvalidIfAny(problems...)
}

func sameTurn(row store.ListingIntakeTurn, input TurnInput) bool {
	return row.MessageID == input.MessageID && equalOptionalText(row.SellerText, input.Text) &&
		slices.Equal(row.MediaIds, input.MediaIDs) && slices.Equal(row.ConfirmFields, input.ConfirmFields)
}

func equalOptionalText(left, right *string) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return *left == *right
}

func confirmFields(fields Fields, definitions []FieldDefinition, keys []string) error {
	known := definitionsByKey(definitions)
	var problems []validation.Problem
	for _, key := range keys {
		field, exists := fields[key]
		if _, defined := known[key]; !defined || !exists {
			problems = append(problems, validation.Problem{Field: "confirm_fields", Code: "unknown", Message: key + " has no proposed value to confirm."})
			continue
		}
		field.Status = FieldConfirmed
		fields[key] = field
	}
	return validation.InvalidIfAny(problems...)
}

func acceptPatches(request ExtractionRequest, fields Fields, candidates []ExtractedPatch) []Patch {
	requested := nextQuestion(request.FieldDefinitions, fields)
	definitions := definitionsByKey(request.FieldDefinitions)
	accepted := make([]Patch, 0, len(candidates))
	seen := map[string]bool{}
	for _, candidate := range candidates {
		definition, exists := definitions[candidate.Field]
		current, hasCurrent := fields[candidate.Field]
		normalizedValue, valueValid := normalizeAllowedValue(definition, candidate.Value)
		if candidate.Field == "condition" {
			normalizedValue, valueValid = conditionValueFromEvidence(request, normalizedValue, valueValid)
		}
		if !exists || seen[candidate.Field] || (hasCurrent && current.Status == FieldConfirmed) ||
			!validConfidence(candidate.Confidence) || !validEvidence(candidate, request) ||
			!valueValid || !valueMatches(definition, normalizedValue) {
			continue
		}
		sourceID := request.MessageID
		if candidate.EvidenceSourcePosition > 0 {
			sourceID = request.Media[candidate.EvidenceSourcePosition-1].ID
		}
		review := candidate.Confidence != ConfidenceHigh || (candidate.EvidenceKind != EvidenceExplicitText && candidate.EvidenceKind != EvidenceExplicitChoice) || candidate.Field == "price_pkr"
		patch := Patch{
			Field: candidate.Field, Value: cloneRaw(normalizedValue),
			Evidence:   Evidence{Kind: candidate.EvidenceKind, SourceID: sourceID, Excerpt: candidate.EvidenceExcerpt},
			Confidence: candidate.Confidence, ReviewRequired: review,
		}
		fields[candidate.Field] = FieldState{
			Value: cloneRaw(normalizedValue), Status: FieldProposed, Evidence: patch.Evidence,
			Confidence: patch.Confidence, ReviewRequired: patch.ReviewRequired,
		}
		seen[candidate.Field] = true
		accepted = append(accepted, patch)
	}
	if request.RequestedField != nil {
		requested = &Question{Field: request.RequestedField.Key, Text: request.RequestedField.Question}
	}
	if requested != nil {
		if _, exists := fields[requested.Field]; exists {
			return accepted
		}
		definition, exists := definitions[requested.Field]
		if exists {
			if patch, ok := directRequestedFieldPatch(request, fields, definition); ok {
				accepted = append(accepted, patch)
			}
		}
	}
	return accepted
}

func directRequestedFieldPatch(request ExtractionRequest, fields Fields, definition FieldDefinition) (Patch, bool) {
	if request.SellerText == nil {
		return Patch{}, false
	}
	if definition.Key == "description" {
		return directDescriptionPatch(request, fields)
	}
	text := strings.TrimSpace(*request.SellerText)
	if text == "" || strings.ContainsAny(text, "?؟") {
		return Patch{}, false
	}
	if isMissingAnswer(text) {
		return directSkippedFieldPatch(request, fields, definition, text), true
	}
	value, ok := directAnswerValue(definition, text)
	if !ok || !valueMatches(definition, value) {
		return Patch{}, false
	}
	excerpt := text
	evidenceKind := EvidenceExplicitText
	if len(definition.AllowedValues) > 0 {
		evidenceKind = EvidenceExplicitChoice
	}
	patch := Patch{
		Field: definition.Key, Value: cloneRaw(value),
		Evidence:   Evidence{Kind: evidenceKind, SourceID: request.MessageID, Excerpt: &excerpt},
		Confidence: ConfidenceHigh, ReviewRequired: definition.Key == "price_pkr",
	}
	fields[definition.Key] = FieldState{
		Value: cloneRaw(value), Status: FieldProposed, Evidence: patch.Evidence,
		Confidence: patch.Confidence, ReviewRequired: patch.ReviewRequired,
	}
	return patch, true
}

func directSkippedFieldPatch(request ExtractionRequest, fields Fields, definition FieldDefinition, text string) Patch {
	excerpt := text
	value := json.RawMessage("null")
	patch := Patch{
		Field: definition.Key, Value: cloneRaw(value),
		Evidence:   Evidence{Kind: EvidenceExplicitText, SourceID: request.MessageID, Excerpt: &excerpt},
		Confidence: ConfidenceHigh,
	}
	fields[definition.Key] = FieldState{
		Value: cloneRaw(value), Status: FieldProposed, Evidence: patch.Evidence,
		Confidence: patch.Confidence, Skipped: true,
	}
	return patch
}

func directAnswerValue(definition FieldDefinition, text string) (json.RawMessage, bool) {
	if definition.Key == "condition" {
		if condition, ok := conditionFromAnswer(text); ok {
			encoded, err := json.Marshal(condition)
			return encoded, err == nil
		}
	}
	if len(definition.AllowedValues) > 0 {
		canonical, ok := allowedValueFromAnswer(text, definition.AllowedValues)
		if !ok {
			return nil, false
		}
		encoded, err := json.Marshal(canonical)
		return encoded, err == nil
	}
	switch definition.ValueType {
	case ValueText:
		answer := trimDirectAnswerPrefix(definition.Key, text)
		encoded, err := json.Marshal(answer)
		return encoded, err == nil
	case ValuePositiveInteger, ValueInteger:
		integer, ok := integerFromAnswer(text)
		if definition.Key == "price_pkr" {
			integer, ok = pricePKRFromAnswer(text)
		}
		if !ok {
			return nil, false
		}
		return json.RawMessage(strconv.FormatInt(integer, 10)), true
	case ValueDecimal:
		number := strings.Trim(strings.TrimSpace(text), " .,")
		if _, err := strconv.ParseFloat(number, 64); err != nil {
			return nil, false
		}
		return json.RawMessage(number), true
	case ValueBoolean:
		normalized := normalizeChoice(text)
		if normalized == "yes" || normalized == "true" {
			return json.RawMessage("true"), true
		}
		if normalized == "no" || normalized == "false" {
			return json.RawMessage("false"), true
		}
	case ValueTextList:
		parts := strings.Split(text, ",")
		values := make([]string, 0, len(parts))
		for _, part := range parts {
			if value := strings.TrimSpace(part); filledText(value) {
				values = append(values, value)
			}
		}
		if len(values) == 0 {
			return nil, false
		}
		encoded, err := json.Marshal(values)
		return encoded, err == nil
	}
	return nil, false
}

func allowedValueFromAnswer(text string, allowedValues []string) (string, bool) {
	normalized := normalizeChoice(text)
	for _, allowed := range allowedValues {
		choice := normalizeChoice(allowed)
		if normalized == choice {
			return allowed, true
		}
	}
	words := " " + normalized + " "
	for _, allowed := range allowedValues {
		choice := normalizeChoice(allowed)
		if choiceIsNegated(normalized, choice) {
			continue
		}
		if strings.Contains(words, " "+choice+" ") {
			return allowed, true
		}
	}
	return "", false
}

func conditionFromAnswer(text string) (string, bool) {
	normalized := " " + normalizeChoice(text) + " "
	if strings.Contains(normalized, " not bad ") {
		return "good", true
	}
	for _, phrase := range []string{" not very good ", " not so good ", " not good ", " bad ", " poor "} {
		if strings.Contains(normalized, phrase) {
			return "fair", true
		}
	}
	return allowedValueFromAnswer(text, []string{"new_with_tags", "like_new", "good", "fair"})
}

func conditionValueFromEvidence(request ExtractionRequest, candidate json.RawMessage, candidateValid bool) (json.RawMessage, bool) {
	if request.SellerText == nil {
		return candidate, candidateValid
	}
	condition, explicit := conditionFromAnswer(*request.SellerText)
	if !explicit {
		return candidate, candidateValid
	}
	encoded, err := json.Marshal(condition)
	return encoded, err == nil
}

func choiceIsNegated(text, choice string) bool {
	words := strings.Fields(text)
	choiceWords := strings.Fields(choice)
	for index := 0; index+len(choiceWords) <= len(words); index++ {
		if !slices.Equal(words[index:index+len(choiceWords)], choiceWords) {
			continue
		}
		start := max(0, index-3)
		for _, preceding := range words[start:index] {
			if preceding == "not" || preceding == "isn't" || preceding == "isnt" || preceding == "never" || preceding == "no" {
				return true
			}
		}
	}
	return false
}

func normalizeChoice(value string) string {
	value = strings.NewReplacer("_", " ", "-", " ").Replace(strings.ToLower(value))
	return strings.Join(strings.Fields(strings.Trim(value, " .,!;:")), " ")
}

func trimDirectAnswerPrefix(field, text string) string {
	prefixes := map[string][]string{
		"title":    {"the title is ", "title is ", "call it "},
		"material": {"the fabric is ", "fabric is ", "it is made from ", "made from "},
		"color":    {"the colour is ", "the color is ", "colour is ", "color is ", "it's ", "it is "},
	}
	trimmed := strings.TrimSpace(text)
	lower := strings.ToLower(trimmed)
	for _, prefix := range prefixes[field] {
		if strings.HasPrefix(lower, prefix) {
			return strings.Trim(strings.TrimSpace(trimmed[len(prefix):]), " .")
		}
	}
	return strings.Trim(trimmed, " .")
}

func integerFromAnswer(text string) (int64, bool) {
	for _, token := range strings.Fields(text) {
		candidate := strings.Trim(token, "RsPKRpkr.,:()")
		candidate = strings.ReplaceAll(candidate, ",", "")
		if integer, err := strconv.ParseInt(candidate, 10, 64); err == nil {
			return integer, true
		}
	}
	return 0, false
}

func pricePKRFromAnswer(text string) (int64, bool) {
	tokens := strings.Fields(strings.NewReplacer(",", "", "-", " ").Replace(strings.ToLower(text)))
	numbers := map[string]int64{
		"zero": 0, "one": 1, "two": 2, "three": 3, "four": 4, "five": 5,
		"six": 6, "seven": 7, "eight": 8, "nine": 9, "ten": 10,
		"eleven": 11, "twelve": 12, "thirteen": 13, "fourteen": 14, "fifteen": 15,
		"sixteen": 16, "seventeen": 17, "eighteen": 18, "nineteen": 19,
		"twenty": 20, "thirty": 30, "forty": 40, "fifty": 50,
		"sixty": 60, "seventy": 70, "eighty": 80, "ninety": 90,
		"aik": 1, "ek": 1, "do": 2, "teen": 3, "char": 4, "chaar": 4,
		"panch": 5, "paanch": 5, "chay": 6, "saat": 7, "aath": 8, "nau": 9,
		"das": 10, "bees": 20, "tees": 30, "chalis": 40, "pachas": 50,
		"saath": 60, "sattar": 70, "assi": 80, "nabbe": 90,
	}
	scales := map[string]int64{
		"thousand": 1_000, "hazar": 1_000, "hazaar": 1_000,
		"lac": 100_000, "lacs": 100_000, "lakh": 100_000, "lakhs": 100_000,
		"million": 1_000_000, "millions": 1_000_000,
		"crore": 10_000_000, "crores": 10_000_000,
	}
	var total, current int64
	recognized := false
	for index := 0; index < len(tokens); index++ {
		token := strings.Trim(tokens[index], " .!?:;()")
		if value, err := strconv.ParseFloat(token, 64); err == nil {
			recognized = true
			if value != float64(int64(value)) {
				if index+1 >= len(tokens) {
					return 0, false
				}
				scale, ok := scales[strings.Trim(tokens[index+1], " .!?:;()")]
				amount := value * float64(scale)
				if !ok || amount != float64(int64(amount)) {
					return 0, false
				}
				total += int64(amount)
				index++
				continue
			}
			current += int64(value)
			continue
		}
		if token == "point" {
			fraction, denominator := int64(0), int64(1)
			end := index + 1
			for ; end < len(tokens); end++ {
				digitToken := strings.Trim(tokens[end], " .!?:;()")
				digit, ok := numbers[digitToken]
				if !ok || digit < 0 || digit > 9 {
					break
				}
				fraction = fraction*10 + digit
				denominator *= 10
			}
			if denominator == 1 || end >= len(tokens) {
				return 0, false
			}
			scale, ok := scales[strings.Trim(tokens[end], " .!?:;()")]
			scaled := (current*denominator + fraction) * scale
			if !ok || scaled%denominator != 0 {
				return 0, false
			}
			total += scaled / denominator
			current = 0
			recognized = true
			index = end
			continue
		}
		if value, ok := numbers[token]; ok {
			current += value
			recognized = true
			continue
		}
		if token == "hundred" {
			if current == 0 {
				current = 1
			}
			current *= 100
			recognized = true
			continue
		}
		if scale, ok := scales[token]; ok {
			if current == 0 {
				current = 1
			}
			total += current * scale
			current = 0
			recognized = true
		}
	}
	amount := total + current
	return amount, recognized && listingprice.ValidPKR(amount)
}

func isMissingAnswer(text string) bool {
	normalized := normalizeChoice(text)
	missing := []string{"unknown", "unspecified", "n a", "none", "null", "i don't know", "dont know", "not sure"}
	return slices.Contains(missing, normalized)
}

func directDescriptionPatch(request ExtractionRequest, fields Fields) (Patch, bool) {
	if _, exists := fields["description"]; exists || request.SellerText == nil {
		return Patch{}, false
	}
	text := strings.TrimSpace(*request.SellerText)
	normalized := strings.ToLower(strings.Join(strings.Fields(text), " "))
	descriptionOpeners := []string{"it is ", "it's ", "this is ", "this item ", "the item ", "my ", "a ", "an "}
	startsAsDescription := false
	for _, opener := range descriptionOpeners {
		if strings.HasPrefix(normalized, opener) {
			startsAsDescription = true
			break
		}
	}
	if !startsAsDescription || strings.ContainsAny(text, "?؟") || len(text) < 20 || len(text) > 3_000 || len(strings.Fields(text)) < 4 {
		return Patch{}, false
	}
	value, err := json.Marshal(text)
	if err != nil {
		return Patch{}, false
	}
	excerpt := text
	patch := Patch{
		Field: "description", Value: value,
		Evidence:   Evidence{Kind: EvidenceExplicitText, SourceID: request.MessageID, Excerpt: &excerpt},
		Confidence: ConfidenceMedium, ReviewRequired: true,
	}
	fields["description"] = FieldState{
		Value: cloneRaw(value), Status: FieldProposed, Evidence: patch.Evidence,
		Confidence: patch.Confidence, ReviewRequired: patch.ReviewRequired,
	}
	return patch, true
}

func validEvidence(patch ExtractedPatch, request ExtractionRequest) bool {
	if patch.EvidenceKind == EvidenceInferred {
		return false
	}
	if patch.EvidenceSourcePosition < 0 || patch.EvidenceSourcePosition > len(request.Media) {
		return false
	}
	if patch.EvidenceExcerpt != nil && len(*patch.EvidenceExcerpt) > 300 {
		return false
	}
	if patch.EvidenceSourcePosition == 0 {
		return request.SellerText != nil && patch.EvidenceKind != EvidenceImageObservation
	}
	return patch.EvidenceKind != EvidenceExplicitText && patch.EvidenceKind != EvidenceExplicitChoice
}

func normalizeAllowedValue(definition FieldDefinition, raw json.RawMessage) (json.RawMessage, bool) {
	if len(definition.AllowedValues) == 0 {
		return raw, true
	}
	var supplied string
	if json.Unmarshal(raw, &supplied) != nil {
		return nil, false
	}
	for _, allowed := range definition.AllowedValues {
		if normalizeChoice(supplied) == normalizeChoice(allowed) {
			normalized, err := json.Marshal(allowed)
			return normalized, err == nil
		}
	}
	return nil, false
}

func validConfidence(value Confidence) bool {
	return value == ConfidenceHigh || value == ConfidenceMedium || value == ConfidenceLow
}

func valueMatches(definition FieldDefinition, raw json.RawMessage) bool {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value any
	if decoder.Decode(&value) != nil {
		return false
	}
	if len(definition.AllowedValues) > 0 {
		text, ok := value.(string)
		if !ok || !slices.Contains(definition.AllowedValues, text) {
			return false
		}
	}
	switch definition.ValueType {
	case ValueText:
		text, ok := value.(string)
		if !ok || !filledText(text) {
			return false
		}
		switch definition.Key {
		case "title":
			return validListingTitle(text)
		case "description":
			return len(strings.TrimSpace(text)) >= 20 && len(strings.TrimSpace(text)) <= 3_000
		case "flaws":
			return len(strings.TrimSpace(text)) <= 1_000
		}
		return true
	case ValuePositiveInteger:
		number, ok := value.(json.Number)
		if !ok {
			return false
		}
		integer, err := strconv.ParseInt(string(number), 10, 64)
		if err != nil || integer <= 0 {
			return false
		}
		return definition.Key != "price_pkr" || listingprice.ValidPKR(integer)
	case ValueInteger:
		number, ok := value.(json.Number)
		if !ok {
			return false
		}
		_, err := strconv.ParseInt(string(number), 10, 64)
		return err == nil
	case ValueDecimal:
		_, ok := value.(json.Number)
		return ok
	case ValueBoolean:
		_, ok := value.(bool)
		return ok
	case ValueTextList:
		values, ok := value.([]any)
		if !ok || len(values) == 0 {
			return false
		}
		for _, item := range values {
			text, ok := item.(string)
			if !ok || !filledText(text) {
				return false
			}
		}
		return true
	default:
		return false
	}
}

func validListingTitle(text string) bool {
	title := strings.TrimSpace(text)
	words := strings.Fields(title)
	if len(title) < 5 || len(title) > 80 || len(words) < 2 || len(words) > 12 {
		return false
	}
	if strings.ContainsAny(title, ",;.!?؟") {
		return false
	}
	normalized := " " + normalizeChoice(title) + " "
	for _, phrase := range []string{
		" i want to sell ", " want to sell ", " selling a ", " selling an ", " sell my ",
		" for sale ", " good condition ", " good shape ", " rs ", " pkr ", " lac ", " lakh ",
	} {
		if strings.Contains(normalized, phrase) {
			return false
		}
	}
	return true
}

func nextQuestion(definitions []FieldDefinition, fields Fields) *Question {
	for _, definition := range definitions {
		if definition.Required {
			if _, filled := fields[definition.Key]; !filled {
				return &Question{Field: definition.Key, Text: definition.Question}
			}
		}
	}
	return nil
}

func definitionsByKey(definitions []FieldDefinition) map[string]FieldDefinition {
	result := make(map[string]FieldDefinition, len(definitions))
	for _, definition := range definitions {
		result[definition.Key] = definition
	}
	return result
}

func attributeValueType(kind string) FieldValueType {
	switch kind {
	case "integer":
		return ValueInteger
	case "decimal":
		return ValueDecimal
	case "boolean":
		return ValueBoolean
	case "text_list":
		return ValueTextList
	default:
		return ValueText
	}
}

func decodeFields(encoded []byte) (Fields, error) {
	if len(encoded) == 0 {
		return Fields{}, nil
	}
	var fields Fields
	if err := decodeStrictJSON(encoded, &fields); err != nil {
		return nil, fmt.Errorf("decode listing intake fields: %w", err)
	}
	if fields == nil {
		fields = Fields{}
	}
	return fields, nil
}

func cloneFields(fields Fields) Fields {
	result := make(Fields, len(fields))
	for key, field := range fields {
		field.Value = cloneRaw(field.Value)
		result[key] = field
	}
	return result
}

func cloneRaw(value json.RawMessage) json.RawMessage {
	return append(json.RawMessage(nil), value...)
}

func filledText(value string) bool {
	normalized := strings.Trim(strings.ToLower(strings.Join(strings.Fields(value), " ")), " .-_")
	if normalized == "" || slices.Contains([]string{"n/a", "na", "none", "not applicable", "not given", "not mentioned", "not provided", "not specified", "null", "unknown", "unspecified"}, normalized) {
		return false
	}
	return !strings.HasPrefix(normalized, "no ") && !strings.HasPrefix(normalized, "not ") && !strings.HasPrefix(normalized, "without ")
}

func hasDuplicates[T comparable](values []T) bool {
	seen := make(map[T]bool, len(values))
	for _, value := range values {
		if seen[value] {
			return true
		}
		seen[value] = true
	}
	return false
}
