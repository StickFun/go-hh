package hh

import (
	"context"
	"fmt"
	"go-hh/utils"
	"io"
	"net/http"
)

func (c *Client) InvalidateToken(ctx context.Context) error {
	resp, err := c.doRequest(ctx, http.MethodDelete, EndpointToken)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	if !utils.IsSuccessfulStatusCode(resp.StatusCode) {
		errBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("http error: status=%d body=%s", resp.StatusCode, string(errBody))
	}

	return nil
}
