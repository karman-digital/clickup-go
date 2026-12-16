package credentials

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	sharedmodels "github.com/karman-digital/clickup/models/shared"
	taskmodels "github.com/karman-digital/clickup/models/tasks"
)

func TestRetryingRequests(t *testing.T) {
	const path = "/task/123?existing=yes"
	const payload = `{"name":"test"}`
	type contextKey struct{}
	ctx := context.WithValue(context.Background(), contextKey{}, "request")
	for _, name := range []string{"generic", "time", "task", "time with context", "generic with context"} {
		t.Run(name, func(t *testing.T) {
			creds := NewClickUpApiKeyCredentials("fixture", "team")
			send := func() (*http.Response, error) {
				switch name {
				case "generic":
					return creds.SendRequest(http.MethodPut, path, []byte(payload))
				case "time":
					return creds.SendTimeTrackingRequest(http.MethodPut, path, []byte(payload), sharedmodels.GetOptions{IncludeTaskTags: true})
				case "task":
					return creds.SendTaskRequest(http.MethodPut, path, []byte(payload), taskmodels.GetTaskOptions{IncludeSubTasks: true})
				case "time with context":
					return creds.SendTimeTrackingRequestWithContext(ctx, http.MethodPut, path, []byte(payload))
				default:
					return creds.SendRequestWithContext(ctx, http.MethodPut, path, []byte(payload))
				}
			}
			creds.client.RetryWaitMin = 0
			creds.client.RetryWaitMax = 0
			creds.client.RetryMax = 1
			attempts := 0
			creds.client.HTTPClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
				attempts++
				defer r.Body.Close()
				body, err := io.ReadAll(r.Body)
				if err != nil || string(body) != payload || r.Method != http.MethodPut || r.URL.String() != "https://api.clickup.com/api/v2"+path {
					t.Fatalf("request %s %s body %q: %v", r.Method, r.URL, body, err)
				}
				if r.Header.Get("Authorization") != "fixture" || r.Header.Get("Content-Type") != "application/json" {
					t.Fatalf("unexpected headers %v", r.Header)
				}
				if strings.HasSuffix(name, "with context") && r.Context().Value(contextKey{}) != "request" {
					t.Fatal("lost caller context")
				}
				status := http.StatusServiceUnavailable
				if attempts == 2 {
					status = http.StatusOK
				}
				return &http.Response{StatusCode: status, Body: http.NoBody}, nil
			})
			resp, err := send()
			if err != nil || resp == nil || resp.StatusCode != http.StatusOK || attempts != 2 {
				t.Fatalf("attempts %d response %v error %v", attempts, resp, err)
			}
			resp.Body.Close()
			failure := errors.New("retries exhausted")
			creds.client.ErrorHandler = func(resp *http.Response, _ error, _ int) (*http.Response, error) { return resp, failure }
			resp, err = send()
			if !errors.Is(err, failure) || attempts != 4 {
				t.Fatalf("attempts %d error %v", attempts, err)
			}
			if (resp != nil) != strings.HasSuffix(name, "with context") {
				t.Fatalf("unexpected response on failure: %v", resp)
			}
		})
	}
}
