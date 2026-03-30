package ticktick

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"golang.org/x/oauth2"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
}

type ProjectResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type TaskResponse struct {
	ID        string `json:"id"`
	ProjectID string `json:"projectId"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Desc      string `json:"desc"`
	StartDate string `json:"startDate"`
	DueDate   string `json:"dueDate"`
	TimeZone  string `json:"timeZone"`
}

type ProjectDataResponse struct {
	Project ProjectResponse `json:"project"`
	Tasks   []TaskResponse  `json:"tasks"`
}

func NewClient(baseURL, accessToken string) (*Client, error) {
	trimmedBaseURL := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if trimmedBaseURL == "" {
		return nil, fmt.Errorf("ticktick base url is required")
	}

	httpClient := oauth2.NewClient(context.Background(), oauth2.StaticTokenSource(&oauth2.Token{
		AccessToken: strings.TrimSpace(accessToken),
		TokenType:   "Bearer",
	}))

	return &Client{
		baseURL:    trimmedBaseURL,
		httpClient: httpClient,
	}, nil
}

func (c *Client) CheckConnection(ctx context.Context) error {
	_, err := c.GetProjects(ctx)
	return err
}

func (c *Client) GetProjects(ctx context.Context) ([]ProjectResponse, error) {
	var projects []ProjectResponse
	if err := c.getJSON(ctx, "/project", &projects); err != nil {
		return nil, err
	}

	return projects, nil
}

func (c *Client) GetProjectData(ctx context.Context, projectID string) (ProjectDataResponse, error) {
	var response ProjectDataResponse
	if err := c.getJSON(ctx, "/project/"+projectID+"/data", &response); err != nil {
		return ProjectDataResponse{}, err
	}

	return response, nil
}

func (c *Client) getJSON(ctx context.Context, path string, target any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("ticktick request %s failed with status %d", path, resp.StatusCode)
	}

	if err := json.NewDecoder(resp.Body).Decode(target); err != nil {
		return fmt.Errorf("decode ticktick response %s: %w", path, err)
	}

	return nil
}
