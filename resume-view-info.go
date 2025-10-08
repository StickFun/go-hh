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
	resp, err := c.doRequest(ctx, http.MethodGet, EndpointResumesMine, nil)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if !utils.IsSuccessfulStatusCode(resp.StatusCode) {
		errBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("http error: status=%d body=%s", resp.StatusCode, string(errBody))
	}

	var resumeViewInfo ResumeViewInfo
	err = json.NewDecoder(resp.Body).Decode(&resumeViewInfo)
	if err != nil {
		return nil, err
	}

	return &resumeViewInfo, nil
}
