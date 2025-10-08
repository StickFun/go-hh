package hh

import (
	"bytes"
	"context"
	"fmt"
	"go-hh/utils"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
)

type Negotiation struct {
	ID string
}

func (c *Client) PostNegotiations(ctx context.Context, message, resumeID, vacancyID string) (*Negotiation, error) {
	buffer := &bytes.Buffer{}
	writer := multipart.NewWriter(buffer)

	writer.WriteField("message", message)
	writer.WriteField("resume_id", resumeID)
	writer.WriteField("vacancy_id", vacancyID)
	writer.Close()

	resp, err := c.doRequest(ctx,
		http.MethodPost,
		EndpointNegotiations,
		WithBody(buffer.Bytes(), writer.FormDataContentType()))
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if !utils.IsSuccessfulStatusCode(resp.StatusCode) {
		errBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("http error: status=%d body=%s", resp.StatusCode, string(errBody))
	}

	locationHeader := resp.Header.Get("Location")
	lastSlashIndex := strings.LastIndex(locationHeader, "/")

	if locationHeader == "" || lastSlashIndex == -1 {
		return nil, fmt.Errorf("response contains empty location")
	}

	return &Negotiation{ID: locationHeader[(lastSlashIndex + 1):]}, nil
}
