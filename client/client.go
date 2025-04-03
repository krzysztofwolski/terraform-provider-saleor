package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// SaleorClient holds the configuration for the Saleor API client
type SaleorClient struct {
	httpClient *http.Client
	ApiURL     string
	AuthToken  string
}

// GraphQLRequest represents a standard GraphQL request payload
type GraphQLRequest struct {
	Query     string                 `json:"query"`
	Variables map[string]interface{} `json:"variables,omitempty"`
}

// GraphQLResponse represents a standard GraphQL response payload
type GraphQLResponse struct {
	Data   json.RawMessage `json:"data"`
	Errors []GraphQLError  `json:"errors,omitempty"`
}

// GraphQLError represents a single error returned by the GraphQL API
type GraphQLError struct {
	Message    string                 `json:"message"`
	Locations  []interface{}          `json:"locations,omitempty"` // Can be more specific if needed
	Path       []interface{}          `json:"path,omitempty"`      // Can be more specific if needed
	Extensions map[string]interface{} `json:"extensions,omitempty"`
}

// Error formats the GraphQL error message
func (e GraphQLError) Error() string {
	return fmt.Sprintf("GraphQL Error: %s (Path: %v)", e.Message, e.Path)
}

// NewClient creates a new Saleor API client
func NewClient(apiURL, authToken string) *SaleorClient {
	return &SaleorClient{
		httpClient: &http.Client{},
		ApiURL:     apiURL,
		AuthToken:  authToken,
	}
}

// ExecuteGraphQL performs a GraphQL query or mutation
func (c *SaleorClient) ExecuteGraphQL(ctx context.Context, query string, variables map[string]interface{}, responseData interface{}) error {
	requestPayload := GraphQLRequest{
		Query:     query,
		Variables: variables,
	}

	requestBody, err := json.Marshal(requestPayload)
	if err != nil {
		return fmt.Errorf("failed to marshal graphql request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.ApiURL, bytes.NewBuffer(requestBody))
	if err != nil {
		return fmt.Errorf("failed to create http request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if c.AuthToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.AuthToken)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to execute http request: %w", err)
	}
	defer resp.Body.Close()

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(responseBody))
	}

	var graphQLResp GraphQLResponse
	if err := json.Unmarshal(responseBody, &graphQLResp); err != nil {
		// Try to unmarshal just for errors if the main structure fails
		var errResp struct {
			Errors []GraphQLError `json:"errors"`
		}
		if json.Unmarshal(responseBody, &errResp) == nil && len(errResp.Errors) > 0 {
			// Combine multiple errors if they exist
			var errorMessages string
			for i, gqlErr := range errResp.Errors {
				if i > 0 {
					errorMessages += "; "
				}
				errorMessages += gqlErr.Error()
			}
			return fmt.Errorf("graphql execution failed: %s", errorMessages)
		}
		return fmt.Errorf("failed to unmarshal graphql response: %w, body: %s", err, string(responseBody))
	}

	if len(graphQLResp.Errors) > 0 {
		// Combine multiple errors if they exist
		var errorMessages string
		for i, gqlErr := range graphQLResp.Errors {
			if i > 0 {
				errorMessages += "; "
			}
			errorMessages += gqlErr.Error()
		}
		return fmt.Errorf("graphql query failed: %s", errorMessages)
	}

	// Unmarshal the actual data into the provided responseData struct
	if responseData != nil && graphQLResp.Data != nil {
		if err := json.Unmarshal(graphQLResp.Data, responseData); err != nil {
			return fmt.Errorf("failed to unmarshal graphql response data: %w", err)
		}
	}

	return nil
}
