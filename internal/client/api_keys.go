package client

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

func apiKeysPath(organizationID string) string {
	return fmt.Sprintf("/organizations/%s/api-keys", url.PathEscape(organizationID))
}

func (c *Client) CreateOrganizationAPIKey(ctx context.Context, organizationID string, input CreateAPIKeyRequest) (*APIKey, error) {
	var result struct {
		Key APIKey `json:"key"`
	}
	err := c.do(ctx, http.MethodPost, apiKeysPath(organizationID), input, &result)
	return &result.Key, err
}

func (c *Client) ListOrganizationAPIKeys(ctx context.Context, organizationID string) ([]APIKey, error) {
	var result struct {
		Keys []APIKey `json:"keys"`
	}
	err := c.do(ctx, http.MethodGet, apiKeysPath(organizationID), nil, &result)
	return result.Keys, err
}

func (c *Client) DeleteOrganizationAPIKey(ctx context.Context, organizationID, keyID string) error {
	body := struct {
		IDs []string `json:"ids"`
	}{IDs: []string{keyID}}
	return c.do(ctx, http.MethodDelete, apiKeysPath(organizationID), body, nil)
}
