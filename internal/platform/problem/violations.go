package problem

// Where a violation is: Violation.In.
const (
	InBody  = "body"
	InQuery = "query"
	InPath  = "path"
)

// What went wrong with a value: Violation.Code. Validator tags without an
// entry here (min, max, gte, lte, …) pass through as their own code.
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
