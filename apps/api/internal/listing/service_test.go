package listing

import "testing"

func TestSellerLifecycleTransitionsAreExplicit(t *testing.T) {
	tests := []struct {
		from    Status
		action  Action
		want    Status
		allowed bool
	}{
		{StatusDraft, ActionSubmit, StatusPendingModeration, true},
		{StatusRejected, ActionSubmit, StatusPendingModeration, true},
		{StatusPublished, ActionPause, StatusPaused, true},
		{StatusPaused, ActionResume, StatusPendingModeration, true},
		{StatusReserved, ActionMarkSold, StatusSold, true},
		{StatusDraft, ActionArchive, StatusArchived, true},
		{StatusPendingModeration, ActionArchive, "", false},
		{StatusSold, ActionSubmit, "", false},
	}
	for _, test := range tests {
		t.Run(string(test.from)+"_"+string(test.action), func(t *testing.T) {
			got, allowed := transition(test.from, test.action)
			if got != test.want || allowed != test.allowed {
				t.Fatalf("transition = %q/%v, want %q/%v", got, allowed, test.want, test.allowed)
			}
		})
	}
}
