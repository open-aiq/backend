package problem

// Where a violation is: Violation.In.
const (
	InBody  = "body"
	InQuery = "query"
	InPath  = "path"
)

// What went wrong with a value: Violation.Code. input.code maps a few
// validator tags (oneof, datetime, uuid4, provider, required_without_all) to
// these; every other tag (min, max, gte, lte, …) passes through as its own
// name, which is why CodeMax and CodeGTE spell the same strings.
const (
	CodeRequired    = "required"     // missing, or none of a set was given
	CodeRequires    = "requires"     // only valid together with another value
	CodeFormat      = "format"       // wrong shape: date, UUID, version, token
	CodeInvalidType = "invalid_type" // wrong JSON or query type
	CodeUnknown     = "unknown"      // a field or query parameter that isn't accepted
	CodeInvalid     = "invalid"      // the request as a whole is invalid
	CodeOneOf       = "one_of"       // not one of the allowed values
	CodeMax         = "max"          // above the maximum
	CodeGTE         = "gte"          // below a lower bound
	CodeMaxRange    = "max_range"    // a date range longer than allowed
	CodeUnsupported = "unsupported"  // the device can't do this yet
	CodeNotNewer    = "not_newer"    // a firmware release that isn't newer
)
