// Package wassel binds a Go WASI application to the Wassel HTTP and SQL host.
package wassel

// Request carries the UTF-8 fields supplied by the transport.
type Request struct {
	Method string
	Path   string
	Body   string
}

// Response is returned to the transport. ContentType and Body must be UTF-8.
type Response struct {
	Status      uint16
	ContentType string
	Body        string
}

var handler func(Request) Response

// Handle registers the component's single handler. Call it from init; a
// WebAssembly reactor runs package initializers but does not call main.
func Handle(fn func(Request) Response) {
	if fn == nil || handler != nil {
		panic("wassel: expected one non-nil handler")
	}
	handler = fn
}

// Row contains text columns in SELECT order. A nil cell represents SQL NULL.
type Row []*string

// Query executes a statement with positional text parameters ($1, $2, ...).
// The host supplies the database connection. Errors may contain database
// details and should not be sent verbatim to HTTP clients.
func Query(statement string, params ...string) ([]Row, error) {
	return query(statement, params)
}
