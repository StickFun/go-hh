package hh

import (
	"context"
	"encoding/json"
	"fmt"
	"go-hh/utils"
	"io"
	"net/http"
)

type VacanciesResponse struct {
	Items        []VacanciesItem         `json:"items"`
	Found        int                     `json:"found"`
	Page         int                     `json:"page"`
	Pages        int                     `json:"pages"`
	PerPage      int                     `json:"per_page"`
	Clusters     []VacanciesClusterItem  `json:"clusters,omitempty"`
	Arguments    []VacanciesArgumentItem `json:"arguments,omitempty"`
	AlternateURL string                  `json:"alternate_url,omitempty"`
	Fixes        *VacanciesFixes         `json:"fixes,omitempty"`
	Suggests     *VacanciesSuggests      `json:"suggests,omitempty"`
}

type VacanciesItem struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	URL    string  `json:"url"`
	Area   Area    `json:"area"`
	Salary *Salary `json:"salary,omitempty"`
}

type VacanciesClusterItem struct {
	ID    string           `json:"id"`
	Name  string           `json:"name"`
	Items []ClusterSubItem `json:"items,omitempty"`
}

type ClusterSubItem struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

type VacanciesArgumentItem struct {
	Argument string   `json:"argument"`
	Values   []string `json:"values,omitempty"`
}

type VacanciesFixes struct {
	Text string `json:"text"`
}

type VacanciesSuggests struct {
	Query string `json:"query"`
}

type Area struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

type Salary struct {
	From     *int   `json:"from,omitempty"`
	To       *int   `json:"to,omitempty"`
	Currency string `json:"currency,omitempty"`
	Gross    *bool  `json:"gross,omitempty"`
}

func (c *Client) GetVacancies(ctx context.Context, queryParams map[string]string) (*VacanciesResponse, error) {
	resp, err := c.doRequest(
		ctx,
		http.MethodGet,
		EndpointVacancies,
		WithQueryParams(queryParams))
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if !utils.IsSuccessfulStatusCode(resp.StatusCode) {
		errBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("http error: status=%d body=%s", resp.StatusCode, string(errBody))
	}

	var vacanciesResponse VacanciesResponse
	err = json.NewDecoder(resp.Body).Decode(&vacanciesResponse)
	if err != nil {
		return nil, err
	}

	return &vacanciesResponse, nil
}
