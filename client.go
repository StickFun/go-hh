package hh

import (
	"context"
	"net/http"
)

type HHClient interface {
	GetUserInfo(ctx context.Context) (*UserInfo, error)
	GetResumeViewInfo(ctx context.Context) (*ResumeViewInfo, error)
	GetResumeStatus(ctx context.Context, resumeID string) (*ResumeStatus, error)
	PublishResume(ctx context.Context, resumeID string) error
	GetSimilarVacancies(ctx context.Context, resumeID string) (*SimilarVacancies, error)
	PostNegotiations(ctx context.Context, message, resumeID, vacancyID string) (*Negotiation, error)
	GetDictionaries(ctx context.Context) (*DictionariesResponse, error)
}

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

func NewClient(opts ...ClientOption) HHClient {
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
