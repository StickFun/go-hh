package hh

import (
	"net/http"
)

type Doer interface {
	Do(req *http.Request) (*http.Response, error)
}

type Client struct {
	HTTPDoer       Doer
	RequestFactory RequestFactory
	AccessToken    string
	UserAgent      string
}

type ClientOption func(*Client)

func NewClient(opts ...ClientOption) *Client {
	client := &Client{
		HTTPDoer:       &http.Client{},
		RequestFactory: &requestFactory{},
		AccessToken:    "",
	}

	for _, opt := range opts {
		opt(client)
	}

	return client
}

func WithUserAgent(userAgent string) ClientOption {
	return func(c *Client) {
		c.UserAgent = userAgent
	}
}

func WithAccessToken(accessToken string) ClientOption {
	return func(c *Client) {
		c.AccessToken = accessToken
	}
}

func WithRequestFactory(requestFactory RequestFactory) ClientOption {
	return func(c *Client) {
		c.RequestFactory = requestFactory
	}
}
