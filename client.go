package hh

import (
	"context"
	"net/http"
)

type HHClient interface {
	GetUserInfo(ctx context.Context) (*UserInfo, error)
	GetResumeViewInfo(ctx context.Context) (*ResumeViewInfo, error)
	GetSimilarVacancies(ctx context.Context, resumeID string) (*SimilarVacancies, error)
	PostNegotiations(ctx context.Context, message, resumeID, vacancyID string) (*Negotiation, error)
}

type HTTPDoer interface {
	Do(req *http.Request) (*http.Response, error)
}

type Client struct {
	HTTPClient     HTTPDoer
	RequestFactory RequestFactory
	AccessToken    string
	UserAgent      string
}

type ClientOption func(*Client)

func NewClient(opts ...ClientOption) HHClient {
	client := &Client{
		HTTPClient:     &http.Client{},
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
