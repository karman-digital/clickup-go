package taskdata

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/karman-digital/clickup/api/shared"
)

func TestDecodeDirectTaskBindsRequestedIdentityAndRequiresArchiveState(t *testing.T) {
	const id = "1242pwmc16m"
	record, err := decodeDirectTask(http.StatusOK, strings.NewReader(`{"id":"1242pwmc16m","archived":false,"list":{"id":"123"}}`), id)
	if err != nil || record.ID != id || record.Archived == nil || *record.Archived {
		t.Fatalf("record=%+v err=%v", record, err)
	}
	for _, body := range []string{
		`{"id":"different","archived":false,"list":{"id":"123"}}`,
		`{"id":"1242pwmc16m","list":{"id":"123"}}`,
		`{"id":"1242pwmc16m","archived":false}`,
	} {
		if _, err := decodeDirectTask(http.StatusOK, strings.NewReader(body), id); err == nil {
			t.Fatalf("accepted incomplete or mismatched task: %s", body)
		}
	}
	if _, err := decodeDirectTask(404, strings.NewReader("provider"), id); !errors.Is(err, shared.ErrResourceNotFound) {
		t.Fatalf("missing task err=%v", err)
	}
	if _, err := decodeDirectTask(401, strings.NewReader(`{"ECODE":"OAUTH_027","err":"Team not authorized"}`), id); !errors.Is(err, shared.ErrResourceNotFound) {
		t.Fatalf("task outside token access err=%v", err)
	}
	if _, err := decodeDirectTask(401, strings.NewReader(`{"ECODE":"OAUTH_019","err":"Oauth token not found"}`), id); err == nil || errors.Is(err, shared.ErrResourceNotFound) {
		t.Fatalf("bad integration credential err=%v", err)
	}
	if _, err := decodeDirectTask(429, strings.NewReader("private body"), id); err == nil || strings.Contains(err.Error(), "private") {
		t.Fatalf("provider failure err=%v", err)
	}
}
