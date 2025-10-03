package hh

import (
	"context"
	"encoding/json"
	"fmt"
	"go-hh/utils"
	"io"
	"net/http"
)

type UserInfo struct {
	AuthType              string `json:"auth_type"`
	IsApplicant           bool   `json:"is_applicant"`
	IsEmployer            bool   `json:"is_employer"`
	IsAdmin               bool   `json:"is_admin"`
	IsHiringManager       bool   `json:"is_hiring_manager"`
	IsApplication         bool   `json:"is_application"`
	IsEmployerIntegration bool   `json:"is_employer_integration"`
	CryptedID             string `json:"crypted_id"`
	ID                    string `json:"id"`
	IsAnonymous           bool   `json:"is_anonymous"`
	Email                 string `json:"email"`
	FirstName             string `json:"first_name"`
	MiddleName            string `json:"middle_name"`
	LastName              string `json:"last_name"`
	ResumesUrl            string `json:"resumes_url"`
	NegotiationsUrl       string `json:"negotiations_url"`
	IsInSearch            bool   `json:"is_in_search"`
	Phone                 string `json:"phone"`
	EmailVerified         bool   `json:"email_verified"`
	CountryID             string `json:"country_id"`
}

func (c *Client) GetUserInfo(ctx context.Context) (*UserInfo, error) {
	req, reqErr := c.RequestFactory.NewRequest(ctx, http.MethodGet, BaseUrl, GetUserInfoEndpoint, nil)
	if reqErr != nil {
		return nil, reqErr
	}

	req.Header.Add("User-Agent", c.UserAgent)
	req.Header.Add("Authorization", c.AccessToken)

	resp, respErr := c.HTTPClient.Do(req)
	if respErr != nil {
		return nil, respErr
	}

	defer resp.Body.Close()

	if !utils.IsSuccessfulStatusCode(resp.StatusCode) {
		errBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("http error: status=%d body=%s", resp.StatusCode, string(errBody))
	}

	var userInfo UserInfo
	decodeErr := json.NewDecoder(resp.Body).Decode(&userInfo)
	if decodeErr != nil {
		return nil, decodeErr
	}

	return &userInfo, nil
}
