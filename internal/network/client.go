package network

import (
	"fmt"

	http "github.com/bogdanfinn/fhttp"
	tls_client "github.com/bogdanfinn/tls-client"
	"github.com/bogdanfinn/tls-client/profiles"
)

// httpClient is the part of the client surface used by this package.
// *tls_client.HttpClient satisfies it, so callers stay transport-agnostic.
type httpClient interface {
	Do(req *http.Request) (*http.Response, error)
}

// NewHTTPClient returns a client that impersonates a Chrome TLS fingerprint.
// Tencent EdgeOne (the CDN in front of the API) serves an HTML
// "Security Verification" page to non-browser TLS handshakes, so the standard
// net/http transport is rejected no matter which headers are sent.
func NewHTTPClient() httpClient {
	options := []tls_client.HttpClientOption{
		tls_client.WithTimeoutSeconds(int(defaultTimeout.Seconds())),
		tls_client.WithClientProfile(profiles.Chrome_120),
		tls_client.WithCookieJar(tls_client.NewCookieJar()),
	}

	client, err := tls_client.NewHttpClient(tls_client.NewNoopLogger(), options...)
	if err != nil {
		// unreachable with static options; kept to satisfy the constructor contract
		panic(fmt.Errorf("new http client: %w", err))
	}

	return client
}
