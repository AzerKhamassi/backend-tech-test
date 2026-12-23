package usecase

import (
	"net/url"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
)

const (
	maxTitleLength    = 200
	maxPhotoURLLength = 2048
)

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}$`)

// InvalidFieldError is returned when a value given by the caller is refused.
type InvalidFieldError struct {
	Field   string
	Message string
}

// Error implements the error interface.
func (e InvalidFieldError) Error() string { return e.Field + " " + e.Message }

func validateOwner(ownerID domain.UserID) error {
	if !uuidPattern.MatchString(ownerID.String()) {
		return InvalidFieldError{Field: "Authorization", Message: "must be a user id in UUID format"}
	}

	return nil
}

// validateAd checks the content of an ad. The prefix tells which ad of a list is faulty.
func validateAd(prefix string, req CreateAdRequest) error {
	switch {
	case strings.TrimSpace(req.Title) == "":
		return InvalidFieldError{Field: prefix + "title", Message: "is required"}
	case utf8.RuneCountInString(req.Title) > maxTitleLength:
		return InvalidFieldError{Field: prefix + "title", Message: "must have at most 200 characters"}
	case strings.ContainsFunc(req.Title, unicode.IsControl):
		return InvalidFieldError{Field: prefix + "title", Message: "must not contain control characters"}
	case req.PriceCents < 0 || req.PriceCents > domain.MaxPriceCents:
		return InvalidFieldError{Field: prefix + "price", Message: "must be between 0 and 1000000000 euros"}
	case !isWebURL(req.PhotoURL):
		return InvalidFieldError{Field: prefix + "photo_url", Message: "must be an http or https URL of at most 2048 characters"}
	default:
		return nil
	}
}

func isWebURL(raw string) bool {
	parsed, err := url.Parse(raw)

	return err == nil && len(raw) <= maxPhotoURLLength && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}
