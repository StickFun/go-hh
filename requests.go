package hh

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const (
	BaseURL                        = "https://api.hh.ru"
	EndpointToken                  = "/oauth/token"
	EndpointMe                     = "/me"
	EndpointResumesMine            = "/resumes/mine"
	EndpointResumesStatus          = "/resumes/%s/status"
	EndpointResumePublish          = "/resumes/%s/publish"
	EndpointResumeSimilarVacancies = "/resumes/%s/similar_vacancies"
	EndpointNegotiations           = "/negotiations"
	EndpointDictionaries           = "/dictionaries"
	EndpointVacancies              = "/vacancies"
)

type RequestFactory interface {
	NewRequest(ctx context.Context, method, baseUrl, endpoint string) (*http.Request, error)
}

type requestFactory struct{}

type RequestOption func(req *http.Request)

func (r *requestFactory) NewRequest(ctx context.Context, method, baseUrl, endpoint string) (*http.Request, error) {
	fullURL, joinErr := url.JoinPath(baseUrl, endpoint)
	if joinErr != nil {
		return nil, joinErr
	}

	req, reqErr := http.NewRequestWithContext(ctx, method, fullURL, nil)
	if reqErr != nil {
		return nil, reqErr
	}

	return req, nil
}

func WithQueryParams(queryParams map[string]string) RequestOption {
	return func(r *http.Request) {
		if len(queryParams) == 0 {
			return
		}

		q := r.URL.Query()

		for k, v := range queryParams {
			q.Set(k, v)
		}

		r.URL.RawQuery = q.Encode()
	}
}

func WithHeader(key, value string) RequestOption {
	return func(r *http.Request) {
		r.Header.Set(key, value)
	}
}

func WithHeaders(headers map[string]string) RequestOption {
	return func(req *http.Request) {
		for key, value := range headers {
			req.Header.Set(key, value)
		}
	}
}

func WithBody(data []byte, contentType string) RequestOption {
	return func(req *http.Request) {
		req.Body = io.NopCloser(bytes.NewReader(data))
		req.ContentLength = int64(len(data))
		req.Header.Set("Content-Type", contentType)

		// Retry-safe approach makes new Reader every retry
		req.GetBody = func() (io.ReadCloser, error) {
			return io.NopCloser(bytes.NewReader(data)), nil
		}
	}
}

func (c *Client) doRequest(
	ctx context.Context,
	method, endpoint string,
	opts ...RequestOption,
) (*http.Response, error) {
	req, err := c.RequestFactory.NewRequest(ctx, method, BaseURL, endpoint)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", c.UserAgent)
	if c.AccessToken != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", strings.TrimPrefix(c.AccessToken, "Bearer ")))
	}

	for _, opt := range opts {
		if opt != nil {
			opt(req)
		}
	}

	return c.HTTPDoer.Do(req)
}
