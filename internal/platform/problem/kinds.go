package problem

import "net/http"

// The API's problem kinds: every error a client can get. Each one's slug is
// the anchor of its entry on https://docs.air-iq.net/reference/errors/, and
// `make swagger:gen` writes them, in Catalog order, to docs/problems.json.
var (
	MalformedRequest = Kind{
		Slug:        "malformed-request",
		Title:       "Malformed request",
		Status:      http.StatusBadRequest,
		Description: "The request could not be decoded.",
	}
	Unauthorized = Kind{
		Slug:        "unauthorized",
		Title:       "Unauthorized",
		Status:      http.StatusUnauthorized,
		Description: "Valid credentials are required.",
	}
	MobileOnly = Kind{
		Slug:        "mobile-app-required",
		Title:       "Mobile app required",
		Status:      http.StatusForbidden,
		Description: "This action is only available in the Open AIQ mobile app.",
	}
	AdminOnly = Kind{
		Slug:        "admin-required",
		Title:       "Admin access required",
		Status:      http.StatusForbidden,
		Description: "This action is only available to Open AIQ admins.",
	}
	NotFound = Kind{
		Slug:        "not-found",
		Title:       "Resource not found",
		Status:      http.StatusNotFound,
		Description: "The requested resource was not found.",
	}
	MethodNotAllowed = Kind{
		Slug:        "method-not-allowed",
		Title:       "Method not allowed",
		Status:      http.StatusMethodNotAllowed,
		Description: "The request method is not supported for this resource.",
	}
	NoReadings = Kind{
		Slug:        "no-readings",
		Title:       "No readings available",
		Status:      http.StatusNotFound,
		Description: "The device has not reported any readings.",
	}
	Conflict = Kind{
		Slug:        "conflict",
		Title:       "Conflict",
		Status:      http.StatusConflict,
		Description: "The request conflicts with the current state of the resource.",
	}
	ContentTooLarge = Kind{
		Slug:        "content-too-large",
		Title:       "Request content too large",
		Status:      http.StatusRequestEntityTooLarge,
		Description: "The request body exceeds the accepted size.",
	}
	UnsupportedMedia = Kind{
		Slug:        "unsupported-media-type",
		Title:       "Unsupported media type",
		Status:      http.StatusUnsupportedMediaType,
		Description: "The request uses an unsupported media type.",
	}
	TooManyRequests = Kind{
		Slug:        "too-many-requests",
		Title:       "Too many requests",
		Status:      http.StatusTooManyRequests,
		Description: "The client sent too many requests; retry later.",
	}
	Validation = Kind{
		Slug:        "validation-error",
		Title:       "Request validation failed",
		Status:      http.StatusUnprocessableEntity,
		Description: "One or more request values are invalid.",
	}
	Internal = Kind{
		Slug:        "internal-error",
		Title:       "Internal server error",
		Status:      http.StatusInternalServerError,
		Description: "The server could not complete the request.",
	}
)

// Catalog lists every kind, in the order the docs show them.
func Catalog() []Kind {
	return []Kind{
		MalformedRequest,
		Unauthorized,
		MobileOnly,
		AdminOnly,
		NotFound,
		MethodNotAllowed,
		NoReadings,
		Conflict,
		ContentTooLarge,
		UnsupportedMedia,
		TooManyRequests,
		Validation,
		Internal,
	}
}
