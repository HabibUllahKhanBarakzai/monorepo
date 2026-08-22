package httpapi

import (
	"net/http"
	"testing"
	"time"
)

func TestRequestTimeoutLeavesRoomToPersistListingIntakeTurns(t *testing.T) {
	got := requestTimeout(http.MethodPost, "/v1/me/listing-intake/sessions/session-id/turns", 30*time.Second)
	if got != 35*time.Second {
		t.Fatalf("listing intake timeout = %s, want 35s", got)
	}
}

func TestRequestTimeoutKeepsTheDefaultForOtherRequests(t *testing.T) {
	tests := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/v1/me/listing-intake/sessions/session-id"},
		{http.MethodPost, "/v1/me/listing-intake/sessions"},
		{http.MethodPost, "/v1/me/listings"},
	}
	for _, test := range tests {
		if got := requestTimeout(test.method, test.path, 30*time.Second); got != 15*time.Second {
			t.Errorf("%s %s timeout = %s, want 15s", test.method, test.path, got)
		}
	}
}
