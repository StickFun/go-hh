package hh

import (
	"context"
	"io"
	"net/http"
	"net/url"
)

const (
	BaseUrl             = "https://api.hh.ru"
	GetUserInfoEndpoint = "/me"
	GetResumesMine      = "/resumes/mine"
	GetSimilarVacancies = "/resumes/%s/similar_vacancies"
	PostNegotiations    = "/negotiations"
)

type RequestFactory interface {
	NewRequest(ctx context.Context, method, baseUrl, endpoint string, body io.Reader) (*http.Request, error)
}

type requestFactory struct{}

func (r *requestFactory) NewRequest(ctx context.Context, method, baseUrl, endpoint string, body io.Reader) (*http.Request, error) {
	url, joinErr := url.JoinPath(baseUrl, endpoint)
	if joinErr != nil {
		return nil, joinErr
	}

	req, reqErr := http.NewRequestWithContext(ctx, method, url, body)
	if reqErr != nil {
		return nil, reqErr
	}

	return req, nil
}
