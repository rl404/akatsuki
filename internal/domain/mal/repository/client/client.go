package client

import (
	"net/http"
	"time"

	"github.com/newrelic/go-agent/v3/newrelic"
	"github.com/rl404/fairy/limit/atomic"
	"github.com/rl404/nagato"
)

// Client is client for mal.
type Client struct {
	Client *nagato.Client
}

// New to create new mal client.
func New(clientID string) *Client {
	c := nagato.New(clientID)
	c.SetLimiter(atomic.New(1, time.Second))
	c.SetHttpClient(&http.Client{
		Timeout: 30 * time.Second,
		Transport: newrelic.NewRoundTripper(&ClientIDTransport{
			Transport: http.DefaultTransport,
			ClientID:  clientID,
		}),
	})
	return &Client{
		Client: c,
	}
}

// ClientIDTransport is http transport with client id.
type ClientIDTransport struct {
	Transport http.RoundTripper
	ClientID  string
}

// RoundTrip is transport roundtrip.
func (c *ClientIDTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req.Header.Add("X-MAL-CLIENT-ID", c.ClientID)
	req.Header.Add("User-Agent", "Akatsuki/0.12.11 (github.com/rl404/akatsuki)")
	return c.Transport.RoundTrip(req)
}
