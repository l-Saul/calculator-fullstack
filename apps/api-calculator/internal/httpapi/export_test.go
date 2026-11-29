package httpapi

// These aliases give the black-box tests in package httpapi_test access to
// the unexported middleware. Files ending in _test.go are compiled only for
// tests, so the aliases never become part of the package API.
var (
	NewRequestLogger  = newRequestLogger
	NewPanicRecoverer = newPanicRecoverer
)
