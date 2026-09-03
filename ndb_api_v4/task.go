package ndb_api_v4

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	sdkclient "github.com/nutanix-core/ntnx-api-go-sdk-internal/era-airavata-go-client/client"
)

// GetTask follows the exact task href supplied by response metadata. Relative
// hrefs are resolved against the configured endpoint; no task route is guessed.
func (c *Client) GetTask(ctx context.Context, href string) (*Task, error) {
	taskURL, err := c.taskURL(href)
	if err != nil {
		return nil, terminalError(err.Error())
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, taskURL.String(), nil)
	if err != nil {
		return nil, terminalError(fmt.Sprintf("create task request: %v", err))
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("Authorization", c.authorization)

	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, NormalizeError(err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, NormalizeError(err)
	}
	if response.StatusCode < 200 || response.StatusCode > 299 {
		return nil, NormalizeError(sdkclient.GenericOpenAPIError{
			Body:   body,
			Status: response.Status,
		})
	}

	var payload map[string]interface{}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, terminalError(fmt.Sprintf("decode linked task response: %v", err))
	}
	taskPayload := payload
	if data, ok := payload["data"].(map[string]interface{}); ok {
		taskPayload = data
	}

	status := mapString(taskPayload, "status", "state")
	return &Task{
		ExtID:   mapString(taskPayload, "extId", "id"),
		Status:  status,
		State:   classifyTaskStatus(status),
		Message: mapString(taskPayload, "message", "errorMessage", "detail"),
	}, nil
}

func (c *Client) taskURL(href string) (*url.URL, error) {
	if strings.TrimSpace(href) == "" {
		return nil, fmt.Errorf("task href is required")
	}
	parsed, err := url.Parse(href)
	if err != nil {
		return nil, fmt.Errorf("parse task href: %w", err)
	}
	if !parsed.IsAbs() {
		parsed = c.baseURL.ResolveReference(parsed)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, fmt.Errorf("task href must use http or https")
	}
	if parsed.Hostname() == "" {
		return nil, fmt.Errorf("task href must include a host")
	}
	if !strings.EqualFold(parsed.Scheme, c.baseURL.Scheme) ||
		!strings.EqualFold(parsed.Hostname(), c.baseURL.Hostname()) ||
		effectivePort(parsed) != effectivePort(c.baseURL) {
		return nil, fmt.Errorf("task href must use the configured NDB v4 origin")
	}
	return parsed, nil
}

func effectivePort(parsed *url.URL) string {
	if parsed.Port() != "" {
		return parsed.Port()
	}
	if parsed.Scheme == "https" {
		return "443"
	}
	return "80"
}

func mapString(values map[string]interface{}, names ...string) string {
	for _, name := range names {
		for key, value := range values {
			if strings.EqualFold(key, name) {
				if text, ok := value.(string); ok {
					return text
				}
			}
		}
	}
	return ""
}

func classifyTaskStatus(status string) TaskState {
	normalized := strings.ToUpper(strings.TrimSpace(status))
	normalized = strings.NewReplacer("-", "_", " ", "_").Replace(normalized)
	switch normalized {
	case "QUEUED", "PENDING", "RUNNING", "IN_PROGRESS", "EXECUTING", "PROCESSING":
		return TaskStateInProgress
	case "SUCCEEDED", "SUCCESS", "COMPLETED", "COMPLETE":
		return TaskStateSucceeded
	case "FAILED", "FAILURE", "ERROR":
		return TaskStateFailed
	case "CANCELED", "CANCELLED", "ABORTED":
		return TaskStateCanceled
	default:
		return TaskStateUnknown
	}
}
