package client

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

func projectPath(organizationID, projectID string) string {
	return fmt.Sprintf("/organizations/%s/projects/%s", url.PathEscape(organizationID), url.PathEscape(projectID))
}

func (c *Client) CreateProject(ctx context.Context, organizationID string, input ProjectWrite) (*Project, error) {
	var result Project
	err := c.do(ctx, http.MethodPost, fmt.Sprintf("/organizations/%s/projects", url.PathEscape(organizationID)), input, &result)
	return &result, err
}

func (c *Client) GetProject(ctx context.Context, organizationID, projectID string) (*Project, error) {
	var result Project
	err := c.do(ctx, http.MethodGet, projectPath(organizationID, projectID), nil, &result)
	return &result, err
}

func (c *Client) ListProjects(ctx context.Context, organizationID string) ([]Project, error) {
	var result struct {
		Projects []Project `json:"projects"`
	}
	err := c.do(ctx, http.MethodGet, fmt.Sprintf("/organizations/%s/projects", url.PathEscape(organizationID)), nil, &result)
	return result.Projects, err
}

func (c *Client) UpdateProject(ctx context.Context, organizationID, projectID string, input ProjectWrite) (*Project, error) {
	var result Project
	err := c.do(ctx, http.MethodPatch, projectPath(organizationID, projectID), input, &result)
	return &result, err
}

func (c *Client) DeleteProject(ctx context.Context, organizationID, projectID string) error {
	return c.do(ctx, http.MethodDelete, projectPath(organizationID, projectID), nil, nil)
}
