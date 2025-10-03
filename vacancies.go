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
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	writer.WriteField("message", message)
	writer.WriteField("resume_id", resumeID)
	writer.WriteField("vacancy_id", vacancyID)
	writer.Close()

	req, reqErr := c.RequestFactory.NewRequest(ctx, http.MethodPost, BaseUrl, PostNegotiations, body)
	if reqErr != nil {
		return nil, reqErr
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())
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

	locationHeader := resp.Header.Get("Location")
	lastSlashIndex := strings.LastIndex(locationHeader, "/")

	fmt.Println(locationHeader)
	fmt.Println(lastSlashIndex)

	if locationHeader == "" || lastSlashIndex == -1 {
		return nil, fmt.Errorf("response contains empty location")
	}

	return &Negotiation{ID: locationHeader[(lastSlashIndex + 1):]}, nil
}
