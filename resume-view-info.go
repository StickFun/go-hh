package hh

import (
	"context"
	"encoding/json"
	"fmt"
	"go-hh/utils"
	"io"
	"net/http"
)

type Resume struct {
	ID            string `json:"id"`
	RealID        string `json:"real_id"`
	AlternateUrl  string `json:"alternate_url"`
	CreatedAt     string `json:"created_at"`
	NextPublishAt string `json:"next_publish_at"`
}

type ResumeViewInfo struct {
	Found   int      `json:"found"`
	Page    int      `json:"page"`
	Pages   int      `json:"pages"`
	PerPage int      `json:"per_page"`
	Resumes []Resume `json:"items"`
}

func (c *Client) GetResumeViewInfo(ctx context.Context) (*ResumeViewInfo, error) {
	req, reqErr := c.RequestFactory.NewRequest(ctx, http.MethodGet, BaseUrl, GetResumesMine, nil)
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

	var resumeViewInfo ResumeViewInfo
	decodeErr := json.NewDecoder(resp.Body).Decode(&resumeViewInfo)
	if decodeErr != nil {
		return nil, decodeErr
	}

	return &resumeViewInfo, nil
}
