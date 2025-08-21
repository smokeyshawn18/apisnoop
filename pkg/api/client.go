package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// Client handles HTTP requests and response processing
type Client struct {
    HTTPClient *http.Client
}

// NewClient creates a new API client with default HTTP settings
func NewClient() *Client {
    return &Client{HTTPClient: &http.Client{}}
}

// GetJSON makes a GET request to a URL and returns indented JSON string
func (c *Client) GetJSON(url string) (string, error) {
    resp, err := c.HTTPClient.Get(url)
    if err != nil {
        return "", fmt.Errorf("GET request error: %w", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return "", errors.New("GET request failed with status: " + resp.Status)
    }

    body, err := io.ReadAll(resp.Body)
    if err != nil {
        return "", fmt.Errorf("error reading response: %w", err)
    }

    var jsonObj map[string]interface{}
    if err := json.Unmarshal(body, &jsonObj); err != nil {
        return "", fmt.Errorf("invalid JSON response: %w", err)
    }

    prettyJSON, err := json.MarshalIndent(jsonObj, "", "  ")
    if err != nil {
        return "", fmt.Errorf("error formatting JSON: %w", err)
    }

    return string(prettyJSON), nil
}
