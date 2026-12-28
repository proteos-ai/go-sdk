//go:build wasip1

package sdk

import (
	"errors"
	"net/http"
)

// errNoDoer is returned by every request of a wasip1 client built without
// WithDoer.
var errNoDoer = errors.New("sdk: no transport: a wasip1 build has no HTTP client, pass WithDoer")

// defaultDoer has nothing to send with under wasip1, so it fails each request
// with a message that names the fix instead of panicking on a nil client.
func defaultDoer() Doer { return noDoer{} }

type noDoer struct{}

func (noDoer) Do(*http.Request) (*http.Response, error) { return nil, errNoDoer }
