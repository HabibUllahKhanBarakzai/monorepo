package moderation

import (
	"errors"
	"testing"

	"github.com/prelovedpk/preloved/apps/api/internal/listing"
	"github.com/prelovedpk/preloved/apps/api/internal/validation"
)

func TestPlanDecisionApprovesWithoutCarryingARejectionNote(t *testing.T) {
	plan, err := planDecision(DecisionInput{Decision: DecisionApprove, Note: "ignored note"})
	if err != nil {
		t.Fatalf("plan approve: %v", err)
	}
	if plan.status != listing.StatusPublished || plan.note != nil {
		t.Fatalf("approve plan = %#v, want published without note", plan)
	}
}

func TestPlanDecisionRequiresAClearRejectionNote(t *testing.T) {
	_, err := planDecision(DecisionInput{Decision: DecisionReject, Note: "too short"})
	var invalid validation.Invalid
	if !errors.As(err, &invalid) || len(invalid.Problems) != 1 || invalid.Problems[0].Field != "note" {
		t.Fatalf("reject error = %#v, want one note problem", err)
	}
}

func TestPlanDecisionNormalizesAndKeepsARejectionNote(t *testing.T) {
	plan, err := planDecision(DecisionInput{Decision: DecisionReject, Note: "  Add   a clear photo of the label.  "})
	if err != nil {
		t.Fatalf("plan reject: %v", err)
	}
	if plan.status != listing.StatusRejected || plan.note == nil || *plan.note != "Add a clear photo of the label." {
		t.Fatalf("reject plan = %#v", plan)
	}
}
