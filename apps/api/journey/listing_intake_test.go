package journey

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/prelovedpk/preloved/apps/api/testdata"
)

func TestSellerBuildsAListingAcrossModelBackedConversationTurns(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03006666666", "hina")
	world.Do(http.MethodPost, "/v1/me/seller", testdata.SoloRegistration())

	categories := world.Do(http.MethodGet, "/v1/listing-categories", nil)
	category := categories.Body["categories"].([]any)[0].(map[string]any)
	fields := category["fields"].([]any)
	if len(fields) == 0 {
		t.Fatal("category exposes no conversational fields")
	}
	construction := findObject(fields, "key", "construction")
	if construction["question"] != "Is it stitched or unstitched?" {
		t.Fatalf("construction question = %v", construction["question"])
	}
	if values := construction["allowed_values"].([]any); len(values) != 2 || values[0] != "stitched" {
		t.Fatalf("construction allowed values = %v", values)
	}

	created := world.Do(http.MethodPost, "/v1/me/listing-intake/sessions", map[string]any{
		"category_id": category["id"],
	})
	if created.Status != http.StatusCreated {
		t.Fatalf("create intake session returned %d: %v", created.Status, created.Body)
	}
	if question := created.Body["next_question"].(map[string]any); question["field"] != "title" {
		t.Fatalf("first question = %v, want title", question)
	}
	sessionID := created.Body["id"].(string)

	image := append([]byte{0xff, 0xd8, 0xff, 0xe0}, make([]byte, 600)...)
	uploaded := world.UploadImage("formal.jpg", image)
	if uploaded.Status != http.StatusCreated {
		t.Fatalf("upload returned %d: %v", uploaded.Status, uploaded.Body)
	}
	mediaID := uploaded.Body["id"].(string)

	world.Model.QueueJSON(`{
      "patches": [
        {"field":"title","value":"Silk formal suit","evidence_kind":"explicit_text","evidence_source_position":0,"evidence_excerpt":"silk formal suit","confidence":"high"},
        {"field":"condition","value":"like_new","evidence_kind":"explicit_text","evidence_source_position":0,"evidence_excerpt":"like new","confidence":"high"},
        {"field":"price_pkr","value":12500,"evidence_kind":"explicit_text","evidence_source_position":0,"evidence_excerpt":"Rs 12,500","confidence":"high"},
        {"field":"construction","value":"stitched","evidence_kind":"explicit_text","evidence_source_position":0,"evidence_excerpt":"stitched","confidence":"high"},
        {"field":"color","value":"emerald","evidence_kind":"image_observation","evidence_source_position":1,"evidence_excerpt":"emerald fabric","confidence":"high"},
        {"field":"not_a_real_field","value":"invented","evidence_kind":"inferred","evidence_source_position":0,"evidence_excerpt":null,"confidence":"low"}
      ]
    }`)
	firstMessageID := uuid.NewString()
	firstTurnBody := map[string]any{
		"turn_seq": 1, "message_id": firstMessageID,
		"text":      "Stitched emerald silk formal suit, like new, Rs 12,500",
		"media_ids": []string{mediaID}, "confirm_fields": []string{},
	}
	first := world.Do(http.MethodPost, "/v1/me/listing-intake/sessions/"+sessionID+"/turns", firstTurnBody)
	if first.Status != http.StatusOK {
		t.Fatalf("first turn returned %d: %v", first.Status, first.Body)
	}
	if first.Body["degraded"] != false || first.Body["ready_for_review"] != false {
		t.Fatalf("first turn state = %v", first.Body)
	}
	if question := first.Body["next_question"].(map[string]any); question["field"] != "description" {
		t.Fatalf("next question = %v, want description", question)
	}
	firstFields := first.Body["fields"].(map[string]any)
	price := firstFields["price_pkr"].(map[string]any)
	if price["value"] != float64(12500) || price["review_required"] != true {
		t.Fatalf("PKR field = %v", price)
	}
	if len(first.Body["patches"].([]any)) != 5 {
		t.Fatalf("accepted patches = %v, want five safe patches", first.Body["patches"])
	}

	modelRequest := world.Model.LatestRequest()
	responseFormat := modelRequest["response_format"].(map[string]any)
	if responseFormat["type"] != "json_object" {
		t.Fatalf("model response format = %v", responseFormat)
	}
	messages := modelRequest["messages"].([]any)
	userContent := messages[1].(map[string]any)["content"].([]any)
	contextText := userContent[0].(map[string]any)["text"].(string)
	if !strings.Contains(contextText, `"allowed_values":["stitched","unstitched"]`) {
		t.Errorf("model context omits canonical construction values: %s", contextText)
	}
	if userContent[1].(map[string]any)["type"] != "image_url" {
		t.Errorf("model request omits image content: %v", userContent)
	}

	world.Model.QueueJSON(`{
      "patches": [
        {"field":"title","value":"A title that must not overwrite the confirmed title","evidence_kind":"explicit_text","evidence_source_position":0,"evidence_excerpt":"title","confidence":"high"},
        {"field":"description","value":"Pure silk formal outfit in excellent wearable condition.","evidence_kind":"explicit_text","evidence_source_position":0,"evidence_excerpt":"Pure silk formal outfit in excellent wearable condition","confidence":"high"},
        {"field":"material","value":"silk","evidence_kind":"explicit_text","evidence_source_position":0,"evidence_excerpt":"pure silk","confidence":"high"},
        {"field":"city","value":"Lahore","evidence_kind":"explicit_text","evidence_source_position":0,"evidence_excerpt":"Lahore","confidence":"high"},
        {"field":"bust_cm","value":91.5,"evidence_kind":"explicit_text","evidence_source_position":0,"evidence_excerpt":"91.5 cm","confidence":"high"}
      ]
    }`)
	secondMessageID := uuid.NewString()
	secondTurnBody := map[string]any{
		"turn_seq": 2, "message_id": secondMessageID,
		"text":      "Yes to the title, condition and price. Pure silk, 91.5 cm bust, shipping from Lahore.",
		"media_ids": []string{}, "confirm_fields": []string{"title", "condition", "price_pkr"},
	}
	second := world.Do(http.MethodPost, "/v1/me/listing-intake/sessions/"+sessionID+"/turns", secondTurnBody)
	if second.Status != http.StatusOK || second.Body["ready_for_review"] != true || second.Body["degraded"] != false {
		t.Fatalf("second turn returned %d: %v", second.Status, second.Body)
	}
	if second.Body["next_question"] != nil {
		t.Fatalf("ready conversation still asks %v", second.Body["next_question"])
	}
	secondFields := second.Body["fields"].(map[string]any)
	if title := secondFields["title"].(map[string]any); title["value"] != "Silk formal suit" || title["status"] != "confirmed" {
		t.Fatalf("confirmed title was overwritten: %v", title)
	}
	if _, exists := secondFields["bust_cm"]; !exists {
		t.Fatalf("decimal category field was not retained: %v", secondFields)
	}

	// Retrying after losing the HTTP response returns the stored result and does
	// not spend another model call.
	replayed := world.Do(http.MethodPost, "/v1/me/listing-intake/sessions/"+sessionID+"/turns", secondTurnBody)
	if replayed.Status != http.StatusOK || replayed.Body["state_version"] != second.Body["state_version"] {
		t.Fatalf("idempotent replay returned %d: %v", replayed.Status, replayed.Body)
	}
	if world.Model.RequestCount() != 2 {
		t.Fatalf("model calls = %d, want two for two distinct turns", world.Model.RequestCount())
	}

	resumed := world.Do(http.MethodGet, "/v1/me/listing-intake/sessions/"+sessionID, nil)
	if resumed.Status != http.StatusOK || resumed.Body["status"] != "ready" || resumed.Body["next_turn_seq"] != float64(3) {
		t.Fatalf("resumed session = %d: %v", resumed.Status, resumed.Body)
	}
	history := resumed.Body["history"].([]any)
	if len(history) != 2 {
		t.Fatalf("resumed history = %v, want two completed turns", history)
	}
	firstHistory := history[0].(map[string]any)
	if firstHistory["message_id"] != firstMessageID || firstHistory["seller_text"] != firstTurnBody["text"] {
		t.Fatalf("first resumed message = %v", firstHistory)
	}
	secondHistory := history[1].(map[string]any)
	if secondHistory["message_id"] != secondMessageID || secondHistory["ready_for_review"] != true {
		t.Fatalf("second resumed message = %v", secondHistory)
	}
	if got := world.Count(`select count(*) from listing_intake_turns where session_id = $1 and status = 'completed'`, sessionID); got != 2 {
		t.Fatalf("completed persisted turns = %d, want 2", got)
	}

	listingDraft := map[string]any{
		"category_id": category["id"], "kind": "single", "inventory_mode": "one_of_one", "quantity": 1,
		"title":       secondFields["title"].(map[string]any)["value"],
		"description": secondFields["description"].(map[string]any)["value"],
		"flaws":       "", "condition": secondFields["condition"].(map[string]any)["value"],
		"price_pkr": secondFields["price_pkr"].(map[string]any)["value"],
		"city":      secondFields["city"].(map[string]any)["value"], "media_ids": []string{mediaID},
		"attributes": map[string]any{
			"construction": secondFields["construction"].(map[string]any)["value"],
			"material":     secondFields["material"].(map[string]any)["value"],
			"color":        secondFields["color"].(map[string]any)["value"],
			"bust_cm":      secondFields["bust_cm"].(map[string]any)["value"],
		},
	}
	listing := world.Do(http.MethodPost, "/v1/me/listings", listingDraft)
	if listing.Status != http.StatusCreated || listing.Body["price_pkr"] != float64(12500) {
		t.Fatalf("listing from conversation returned %d: %v", listing.Status, listing.Body)
	}

	// A different authenticated seller cannot use a guessed conversation ID.
	world.SignsUp("03007777777", "saira")
	world.Do(http.MethodPost, "/v1/me/seller", testdata.SoloRegistration())
	foreign := world.Do(http.MethodGet, "/v1/me/listing-intake/sessions/"+sessionID, nil)
	if foreign.Status != http.StatusNotFound {
		t.Fatalf("foreign conversation returned %d: %v", foreign.Status, foreign.Body)
	}
}

func TestTimedOutListingTurnDegradesAndTheSameTurnCanRecover(t *testing.T) {
	world := testdata.NewWorld(t)
	world.SignsUp("03008888888", "amna")
	world.Do(http.MethodPost, "/v1/me/seller", testdata.SoloRegistration())
	categories := world.Do(http.MethodGet, "/v1/listing-categories", nil)
	category := categories.Body["categories"].([]any)[0].(map[string]any)
	created := world.Do(http.MethodPost, "/v1/me/listing-intake/sessions", map[string]any{"category_id": category["id"]})
	sessionID := created.Body["id"].(string)

	world.Model.Queue(testdata.ModelReply{Status: http.StatusOK, Content: `{"patches":[]}`, Delay: time.Second})
	messageID := uuid.NewString()
	body := map[string]any{
		"turn_seq": 1, "message_id": messageID, "text": "Silk formal suit",
		"media_ids": []string{}, "confirm_fields": []string{},
	}
	failed := world.Do(http.MethodPost, "/v1/me/listing-intake/sessions/"+sessionID+"/turns", body)
	if failed.Status != http.StatusOK || failed.Body["degraded"] != true || failed.Body["error_code"] != "listing_extraction_failed" {
		t.Fatalf("timed out turn = %d: %v", failed.Status, failed.Body)
	}
	stillOpen := world.Do(http.MethodGet, "/v1/me/listing-intake/sessions/"+sessionID, nil)
	if stillOpen.Body["next_turn_seq"] != float64(1) {
		t.Fatalf("failed turn advanced the sequence: %v", stillOpen.Body)
	}
	if got := world.Count(`select count(*) from listing_intake_turns where session_id = $1 and status = 'failed'`, sessionID); got != 1 {
		t.Fatalf("failed persisted turns = %d, want 1", got)
	}
	manual := world.Do(http.MethodPost, "/v1/me/listings", validListingBody(category["id"].(string), nil))
	if manual.Status != http.StatusCreated {
		t.Fatalf("manual listing fallback returned %d: %v", manual.Status, manual.Body)
	}

	world.Model.QueueJSON(`{"patches":[{"field":"title","value":"Silk formal suit","evidence_kind":"explicit_text","evidence_source_position":0,"evidence_excerpt":"Silk formal suit","confidence":"high"}]}`)
	recovered := world.Do(http.MethodPost, "/v1/me/listing-intake/sessions/"+sessionID+"/turns", body)
	if recovered.Status != http.StatusOK || recovered.Body["degraded"] != false {
		t.Fatalf("recovered turn = %d: %v", recovered.Status, recovered.Body)
	}
	if question := recovered.Body["next_question"].(map[string]any); question["field"] != "description" {
		t.Fatalf("recovered next question = %v", question)
	}
	if got := world.Count(`select count(*) from listing_intake_turns where session_id = $1 and status = 'completed'`, sessionID); got != 1 {
		t.Fatalf("recovered persisted turns = %d, want 1", got)
	}
	if world.Model.RequestCount() != 2 {
		t.Fatalf("model calls = %d, want timeout plus explicit retry", world.Model.RequestCount())
	}
}

func findObject(values []any, key string, expected any) map[string]any {
	for _, value := range values {
		object := value.(map[string]any)
		if object[key] == expected {
			return object
		}
	}
	return nil
}
