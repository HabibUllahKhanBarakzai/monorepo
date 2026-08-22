package notification

import (
	"testing"

	"github.com/google/uuid"
)

func TestHubRoutesOnlyToTheRecipientAndBoundsSlowSubscribers(t *testing.T) {
	hub := NewHub()
	recipient := uuid.New()
	other := uuid.New()
	stream, unsubscribe := hub.Subscribe(recipient)
	defer unsubscribe()
	otherStream, unsubscribeOther := hub.Subscribe(other)
	defer unsubscribeOther()

	item := Item{ID: uuid.New(), RecipientUserID: recipient}
	hub.Publish(item)
	if got := <-stream; got.Notification == nil || got.Notification.ID != item.ID {
		t.Fatalf("notification = %#v, want %s", got, item.ID)
	}
	select {
	case got := <-otherStream:
		t.Fatalf("other user received %#v", got)
	default:
	}

	for range 20 {
		hub.Publish(Item{ID: uuid.New(), RecipientUserID: recipient})
	}
	if got := len(stream); got > 8 {
		t.Fatalf("buffer grew to %d, want at most 8", got)
	}
}
