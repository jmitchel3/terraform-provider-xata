package client

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

func branchCollectionPath(organizationID, projectID string) string {
	return fmt.Sprintf("/organizations/%s/projects/%s/branches", url.PathEscape(organizationID), url.PathEscape(projectID))
}

func branchPath(organizationID, projectID, branchID string) string {
	return branchCollectionPath(organizationID, projectID) + "/" + url.PathEscape(branchID)
}

func (c *Client) CreateBranch(ctx context.Context, organizationID, projectID string, input BranchCreationDetails) (*Branch, error) {
	var created Branch
	err := c.do(ctx, http.MethodPost, branchCollectionPath(organizationID, projectID), input, &created)
	return &created, err
}

func (c *Client) GetBranch(ctx context.Context, organizationID, projectID, branchID string) (*Branch, error) {
	var result Branch
	err := c.do(ctx, http.MethodGet, branchPath(organizationID, projectID, branchID), nil, &result)
	return &result, err
}

func (c *Client) ListBranches(ctx context.Context, organizationID, projectID string) ([]Branch, error) {
	var result struct {
		Branches []Branch `json:"branches"`
	}
	err := c.do(ctx, http.MethodGet, branchCollectionPath(organizationID, projectID), nil, &result)
	return result.Branches, err
}

func (c *Client) UpdateBranch(ctx context.Context, organizationID, projectID, branchID string, input BranchUpdateDetails) error {
	return c.do(ctx, http.MethodPatch, branchPath(organizationID, projectID, branchID), input, nil)
}

func (c *Client) DeleteBranch(ctx context.Context, organizationID, projectID, branchID string) error {
	return c.do(ctx, http.MethodDelete, branchPath(organizationID, projectID, branchID), nil, nil)
}

func (c *Client) GetBranchCredentials(ctx context.Context, organizationID, projectID, branchID, username string) (*BranchCredentials, error) {
	path := branchPath(organizationID, projectID, branchID) + "/credentials"
	if username != "" {
		path += "?username=" + url.QueryEscape(username)
	}
	var result BranchCredentials
	err := c.do(ctx, http.MethodGet, path, nil, &result)
	return &result, err
}
