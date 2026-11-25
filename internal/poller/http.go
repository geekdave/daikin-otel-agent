package poller

import (
	"errors"
	"net/http"
	"net/url"
	"time"
)

// Never replay credentials or authenticated device requests at a redirect target.
func newHTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout: timeout,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

// url.Error includes the request URL, which can contain a private device ID.
func transportError(err error) error {
	var requestErr *url.Error
	if errors.As(err, &requestErr) {
		return requestErr.Err
	}
	return err
}
