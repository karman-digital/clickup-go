package credentials

import (
	"bytes"
	"context"
	"fmt"
	"net/http"

	"github.com/hashicorp/go-retryablehttp"
	sharedmodels "github.com/karman-digital/clickup/models/shared"
	taskmodels "github.com/karman-digital/clickup/models/tasks"
)

func (c *Credentials) SendTimeTrackingRequestWithContext(ctx context.Context, method, path string, body []byte) (*http.Response, error) {
	req, err := retryablehttp.NewRequest(method, fmt.Sprintf("https://api.clickup.com/api/v2%s", path), body)
	if err != nil {
		return nil, err
	}
	req = req.WithContext(ctx)
	if c.apiKey != "" {
		req.Header.Set("Authorization", c.apiKey)
	}
	req.Header.Set("Content-Type", "application/json")
	return c.client.Do(req)
}

func (c *Credentials) SendRequestWithContext(ctx context.Context, method, path string, body []byte) (*http.Response, error) {
	req, err := retryablehttp.NewRequest(method, fmt.Sprintf("https://api.clickup.com/api/v2%s", path), body)
	if err != nil {
		return nil, err
	}
	req = req.WithContext(ctx)
	c.setRequestHeaders(req.Request)
	return c.client.Do(req)
}

// SendRequestOnceWithContext sends a write without replaying its body or following redirects.
func (c *Credentials) SendRequestOnceWithContext(ctx context.Context, method, path string, body []byte) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, "https://api.clickup.com/api/v2"+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.GetBody = nil
	c.setRequestHeaders(req)
	client := *c.client.HTTPClient
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return client.Do(req)
}

func (c *Credentials) setRequestHeaders(req *http.Request) {
	if c.apiKey != "" {
		req.Header.Set("Authorization", c.apiKey)
	}
	req.Header.Set("Content-Type", "application/json")
}

func (c *Credentials) SendTimeTrackingRequest(method, path string, body []byte, opts ...sharedmodels.GetOptions) (*http.Response, error) {
	req, err := retryablehttp.NewRequest(method, fmt.Sprintf("https://api.clickup.com/api/v2%s", path), body)
	if err != nil {
		return nil, err
	}
	if c.apiKey != "" {
		req.Header.Set("Authorization", c.apiKey)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (c *Credentials) SendTaskRequest(method, path string, body []byte, opts ...taskmodels.GetTaskOptions) (*http.Response, error) {
	req, err := retryablehttp.NewRequest(method, fmt.Sprintf("https://api.clickup.com/api/v2%s", path), body)
	if err != nil {
		return nil, err
	}
	if c.apiKey != "" {
		req.Header.Set("Authorization", c.apiKey)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (c *Credentials) SendRequest(method, path string, body []byte) (*http.Response, error) {
	req, err := retryablehttp.NewRequest(method, fmt.Sprintf("https://api.clickup.com/api/v2%s", path), body)
	if err != nil {
		return nil, err
	}
	if c.apiKey != "" {
		req.Header.Set("Authorization", c.apiKey)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
