package hh

import (
	"context"
	"encoding/json"
	"fmt"
	"go-hh/utils"
	"io"
	"net/http"
)

type Phone struct {
	City      string `json:"city"`
	Comment   string `json:"comment"`
	Country   string `json:"country"`
	Formatted string `json:"formatted"`
	Number    string `json:"string"`
}

type Contacts struct {
	CallTrackingEnabled bool    `json:"call_tracking_enabled"`
	Email               string  `json:"email"`
	Name                string  `json:"name"`
	Phones              []Phone `json:"phones"`
}

type Vacancy struct {
	ID                      string   `json:"id"`
	Name                    string   `json:"name"`
	AcceptIncompleteResumes bool     `json:"accept_incomplete_resumes"`
	AlternateUrl            string   `json:"alternate_url"`
	Contacts                Contacts `json:"contacts"`
	HasTest                 bool     `json:"has_test"`
}

type SimilarVacancies struct {
	Vacancies []Vacancy `json:"items"`
	Found     int       `json:"found"`
	Page      int       `json:"page"`
	Pages     int       `json:"pages"`
	PerPage   int       `json:"per_page"`
}

func (c *Client) GetSimilarVacancies(ctx context.Context, resumeID string) (*SimilarVacancies, error) {
	endpoint := fmt.Sprintf(GetSimilarVacancies, resumeID)
	req, reqErr := c.RequestFactory.NewRequest(ctx, http.MethodGet, BaseUrl, endpoint, nil)
	if reqErr != nil {
		return nil, reqErr
	}

	req.Header.Add("User-Agent", c.UserAgent)
	req.Header.Add("Authorization", c.AccessToken)

	resp, respErr := c.HTTPClient.Do(req)
	if respErr != nil {
		return nil, respErr
	}

	if !utils.IsSuccessfulStatusCode(resp.StatusCode) {
		errBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("http error: status=%d body=%s", resp.StatusCode, string(errBody))
	}

	defer resp.Body.Close()

	var similarVacancies SimilarVacancies
	decodeErr := json.NewDecoder(resp.Body).Decode(&similarVacancies)
	if decodeErr != nil {
		return nil, decodeErr
	}

	return &similarVacancies, decodeErr
}
