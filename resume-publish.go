package hh

import (
	"context"
	"fmt"
	"go-hh/utils"
	"io"
	"net/http"
)

func (c *Client) PublishResume(ctx context.Context, resumeID string) error {
	endpoint := fmt.Sprintf(EndpointResumePublish, resumeID)
	resp, err := c.doRequest(ctx, http.MethodPost, endpoint, nil)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	if !utils.IsSuccessfulStatusCode(resp.StatusCode) {
		errBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("http error: status=%d body=%s",
			resp.StatusCode,
			string(errBody))
	}

	return nil
}
