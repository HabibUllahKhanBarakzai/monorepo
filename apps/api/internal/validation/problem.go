// Package validation defines field problems shared by domain capabilities.
package validation

import "strings"

// Problem is one actionable issue with one input field.
type Problem struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Invalid carries every problem found in one validation pass.
type Invalid struct {
	Problems []Problem
}

func (e Invalid) Error() string {
	parts := make([]string, 0, len(e.Problems))
	for _, problem := range e.Problems {
		parts = append(parts, problem.Field+": "+problem.Code)
	}
	return "invalid: " + strings.Join(parts, ", ")
}

// InvalidIfAny returns nil when validation found no problems.
func InvalidIfAny(problems ...Problem) error {
	if len(problems) == 0 {
		return nil
	}
	return Invalid{Problems: problems}
}
