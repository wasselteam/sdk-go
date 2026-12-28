//go:build !wasip1

package wassel

import "errors"

// Allow ordinary Go tests of application code outside a Wassel host.
func query(string, []string) ([]Row, error) {
	return nil, errors.New("wassel: SQL requires a WASI guest")
}
