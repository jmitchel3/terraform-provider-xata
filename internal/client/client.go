package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const DefaultBaseURL = "https://api.xata.tech"

var ErrNotFound = errors.New("xata resource not found")

type NotFoundError struct {
	Message string
}

func (e *NotFoundError) Error() string {
	if e.Message == "" {
		return ErrNotFound.Error()
	}
	return fmt.Sprintf("%s: %s", ErrNotFound, e.Message)
}

func (e *NotFoundError) Unwrap() error {
	return ErrNotFound
}

type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("Xata API returned HTTP %d: %s", e.StatusCode, e.Message)
}

type Client struct {
	baseURL    *url.URL
	token      string
	userAgent  string
	httpClient *http.Client
}

func New(token, endpoint, version string) (*Client, error) {
	if strings.TrimSpace(token) == "" {
		return nil, errors.New("Xata API token must not be empty")
	}
	if strings.TrimSpace(endpoint) == "" {
		endpoint = DefaultBaseURL
	}

	baseURL, err := url.Parse(strings.TrimRight(endpoint, "/"))
	if err != nil {
		return nil, fmt.Errorf("parse Xata API endpoint: %w", err)
	}
	if baseURL.Scheme != "http" && baseURL.Scheme != "https" {
		return nil, fmt.Errorf("Xata API endpoint must use http or https")
	}
	if baseURL.Host == "" {
		return nil, fmt.Errorf("Xata API endpoint must include a host")
	}

	return &Client{
		baseURL:   baseURL,
		token:     token,
		userAgent: "terraform-provider-xata/" + version,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}, nil
}

func (c *Client) do(ctx context.Context, method, path string, body, result any) error {
	relativeURL, err := url.Parse(path)
	if err != nil {
		return fmt.Errorf("parse Xata API request path: %w", err)
	}
	requestURL := *c.baseURL
	rawPath := strings.TrimRight(c.baseURL.EscapedPath(), "/") + "/" + strings.TrimLeft(relativeURL.EscapedPath(), "/")
	decodedPath, err := url.PathUnescape(rawPath)
	if err != nil {
		return fmt.Errorf("decode Xata API request path: %w", err)
	}
	requestURL.Path = decodedPath
	requestURL.RawPath = rawPath
	requestURL.RawQuery = relativeURL.RawQuery

	var requestBody io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encode Xata API request: %w", err)
		}
		requestBody = bytes.NewReader(payload)
	}

	req, err := http.NewRequestWithContext(ctx, method, requestURL.String(), requestBody)
	if err != nil {
		return fmt.Errorf("create Xata API request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("send Xata API request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		payload, readErr := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		if readErr != nil {
			return fmt.Errorf("read Xata API error response: %w", readErr)
		}
		message := strings.TrimSpace(string(payload))
		var apiMessage struct {
			Message string `json:"message"`
			Error   string `json:"error"`
		}
		if json.Unmarshal(payload, &apiMessage) == nil {
			switch {
			case apiMessage.Message != "":
				message = apiMessage.Message
			case apiMessage.Error != "":
				message = apiMessage.Error
			}
		}
		if message == "" {
			message = http.StatusText(resp.StatusCode)
		}
		if resp.StatusCode == http.StatusNotFound {
			return &NotFoundError{Message: message}
		}
		return &APIError{StatusCode: resp.StatusCode, Message: message}
	}

	if result == nil || resp.StatusCode == http.StatusNoContent {
		io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
		return nil
	}
	if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
		return fmt.Errorf("decode Xata API response: %w", err)
	}
	return nil
}
