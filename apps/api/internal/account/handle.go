package account

import (
	"strconv"
	"strings"
	"unicode"
)

// Unavailable says why a handle or slug cannot be claimed. The empty value means
// it can.
type Unavailable string

const (
	Available          Unavailable = ""
	TooShort           Unavailable = "too_short"
	TooLong            Unavailable = "too_long"
	InvalidCharacters  Unavailable = "invalid_characters"
	Reserved           Unavailable = "reserved"
	Taken              Unavailable = "taken"
	BadEdges           Unavailable = "bad_edges"
	RepeatedSeparators Unavailable = "repeated_separators"
)

// Message is the sentence shown to the user. Keeping the copy next to the reason
// stops three surfaces inventing three different phrasings of "already taken".
func (u Unavailable) Message(subject string) string {
	switch u {
	case TooShort:
		return subject + " is too short."
	case TooLong:
		return subject + " is too long."
	case InvalidCharacters:
		return "Use letters, numbers, dots and underscores only."
	case Reserved:
		return "That one is reserved."
	case Taken:
		return "That one is taken."
	case BadEdges:
		return "Start and end with a letter or number."
	case RepeatedSeparators:
		return "No two separators in a row."
	default:
		return ""
	}
}

const (
	handleMinLength = 3
	handleMaxLength = 30
	slugMinLength   = 3
	slugMaxLength   = 40
)

// NormaliseHandle lowercases and trims. Case is not part of a handle's identity:
// storing it lowercased is what makes `Sana` and `sana` collide on the unique
// index rather than becoming two accounts a buyer cannot tell apart.
func NormaliseHandle(raw string) string {
	return strings.ToLower(strings.TrimSpace(raw))
}

// InspectHandle checks everything about a handle that does not need the
// database. Uniqueness and the reserved list are checked by the service.
func InspectHandle(handle string) Unavailable {
	return inspectToken(handle, handleMinLength, handleMaxLength, "_.")
}

// InspectSlug checks a storefront slug's shape. Slugs allow dashes and not dots,
// because they appear in a URL path where a dot reads as a file extension.
func InspectSlug(slug string) Unavailable {
	return inspectToken(slug, slugMinLength, slugMaxLength, "-")
}

func inspectToken(token string, minLength, maxLength int, separators string) Unavailable {
	switch {
	case len(token) < minLength:
		return TooShort
	case len(token) > maxLength:
		return TooLong
	}

	for _, r := range token {
		isAlphanumeric := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
		if !isAlphanumeric && !strings.ContainsRune(separators, r) {
			return InvalidCharacters
		}
	}

	// A leading or trailing separator makes two visually distinct handles read
	// as the same name, which is the cheap half of impersonation.
	if strings.ContainsAny(token[:1], separators) || strings.ContainsAny(token[len(token)-1:], separators) {
		return BadEdges
	}
	for i := 1; i < len(token); i++ {
		if strings.ContainsAny(token[i:i+1], separators) && strings.ContainsAny(token[i-1:i], separators) {
			return RepeatedSeparators
		}
	}
	return Available
}

// SlugFromName derives a storefront slug from its display name.
//
// Derived once and then editable: the slug is an SEO surface, so it must not
// churn after traffic exists, but the seller should still get a sane default
// rather than an empty field.
func SlugFromName(name string) string {
	var b strings.Builder
	b.Grow(len(name))
	lastWasDash := true // suppresses a leading dash

	for _, r := range strings.ToLower(strings.TrimSpace(name)) {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
			lastWasDash = false
		case unicode.IsSpace(r) || r == '-' || r == '_' || r == '.' || r == '&':
			if !lastWasDash {
				b.WriteRune('-')
				lastWasDash = true
			}
		default:
			// Urdu script and anything else non-ASCII is dropped rather than
			// transliterated: a wrong transliteration in a permanent URL is
			// worse than a shorter one the seller can edit.
		}
	}

	slug := strings.Trim(b.String(), "-")
	if len(slug) > slugMaxLength {
		slug = strings.Trim(slug[:slugMaxLength], "-")
	}
	return slug
}

// suggestHandles produces candidates in the order a person would try them. It
// takes the availability check as a function so the ordering logic stays pure
// and the database round trips stay in the service.
func suggestHandles(base string, isFree func(string) bool, want int) []string {
	trimmed := strings.Trim(base, "._")
	if trimmed == "" {
		trimmed = "seller"
	}

	candidates := make([]string, 0, want*4)
	add := func(s string) {
		if len(s) >= handleMinLength && len(s) <= handleMaxLength {
			candidates = append(candidates, s)
		}
	}

	add(trimmed + ".pk")
	add(trimmed + "_pk")
	add("the." + trimmed)
	for n := 1; n <= 9; n++ {
		add(trimmed + strconv.Itoa(n))
	}
	add(trimmed + "_official")

	suggestions := make([]string, 0, want)
	seen := map[string]bool{base: true}
	for _, c := range candidates {
		if len(suggestions) == want {
			break
		}
		if seen[c] || InspectHandle(c) != Available || !isFree(c) {
			continue
		}
		seen[c] = true
		suggestions = append(suggestions, c)
	}
	return suggestions
}
