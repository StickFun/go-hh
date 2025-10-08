package hh

import (
	"context"
	"encoding/json"
	"fmt"
	"go-hh/utils"
	"io"
	"net/http"
)

type ResumeStatus struct {
	Blocked            bool   `json:"blocked"`
	CanPublishOrUpdate bool   `json:"can_publish_or_update,omitempty"`
	Finished           bool   `json:"finished"`
	PublishUrl         string `json:"publish_url"`
}

func (c *Client) GetResumeStatus(ctx context.Context, resumeID string) (*ResumeStatus, error) {
	endpoint := fmt.Sprintf(EndpointResumesStatus, resumeID)
	resp, err := c.doRequest(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if !utils.IsSuccessfulStatusCode(resp.StatusCode) {
		errBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("http error: status=%d body=%s",
			resp.StatusCode,
			string(errBody))
	}

	var resumeStatus ResumeStatus
	decodeErr := json.NewDecoder(resp.Body).Decode(&resumeStatus)
	if decodeErr != nil {
		return nil, decodeErr
	}

	return &resumeStatus, nil
}
