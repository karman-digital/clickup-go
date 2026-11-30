package credentials

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestSendRequestOnceDoesNotRetryOrFollowRedirect(t *testing.T) {
	for _, path := range []string{"/task/task/comment", "/comment/458/reply"} {
		for _, status := range []int{0, 307, 503} {
			t.Run(path+"/"+http.StatusText(status), func(t *testing.T) {
				creds := NewClickUpApiKeyCredentials("fixture", "test")
				attempts := 0
				creds.client.HTTPClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
					attempts++
					body, err := io.ReadAll(r.Body)
					if err != nil || r.URL.Path != "/api/v2"+path || r.Method != "POST" ||
						r.Header.Get("Authorization") != "fixture" || r.Header.Get("Content-Type") != "application/json" ||
						string(body) != `{"comment_text":"fixture","notify_all":false}` || r.GetBody != nil {
						t.Fatalf("unexpected request %v %s %v", r.URL, body, err)
					}
					if status == 0 {
						return nil, errors.New("network failure")
					}
					return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader("")),
						Header: http.Header{"Location": {"/api/v2/duplicate"}}}, nil
				})
				resp, err := creds.SendRequestOnceWithContext(context.Background(), http.MethodPost, path, []byte(`{"comment_text":"fixture","notify_all":false}`))
				if attempts != 1 || (status == 0 && err == nil) || (status != 0 && (err != nil || resp.StatusCode != status)) {
					t.Fatalf("attempts=%d response=%v err=%v", attempts, resp, err)
				}
				if resp != nil {
					resp.Body.Close()
				}
			})
		}
	}
}
