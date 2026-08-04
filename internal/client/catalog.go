package client

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

func (c *Client) GetOrganization(ctx context.Context, organizationID string) (*Organization, error) {
	var result Organization
	err := c.do(ctx, http.MethodGet, "/organizations/"+url.PathEscape(organizationID), nil, &result)
	return &result, err
}

func (c *Client) ListOrganizations(ctx context.Context) ([]Organization, error) {
	var result struct {
		Organizations []Organization `json:"organizations"`
	}
	err := c.do(ctx, http.MethodGet, "/organizations", nil, &result)
	return result.Organizations, err
}

func (c *Client) ListRegions(ctx context.Context, organizationID string) ([]Region, error) {
	var result struct {
		Regions []Region `json:"regions"`
	}
	err := c.do(ctx, http.MethodGet, fmt.Sprintf("/organizations/%s/regions", url.PathEscape(organizationID)), nil, &result)
	return result.Regions, err
}

func (c *Client) ListInstanceTypes(ctx context.Context, organizationID, region string) ([]InstanceType, error) {
	var result struct {
		InstanceTypes []InstanceType `json:"instanceTypes"`
	}
	path := fmt.Sprintf("/organizations/%s/instanceTypes?region=%s", url.PathEscape(organizationID), url.QueryEscape(region))
	err := c.do(ctx, http.MethodGet, path, nil, &result)
	return result.InstanceTypes, err
}

func (c *Client) ListImages(ctx context.Context, organizationID, region string) ([]Image, error) {
	var result struct {
		Images []Image `json:"images"`
	}
	path := fmt.Sprintf("/organizations/%s/images", url.PathEscape(organizationID))
	if region != "" {
		path += "?region=" + url.QueryEscape(region)
	}
	err := c.do(ctx, http.MethodGet, path, nil, &result)
	return result.Images, err
}
