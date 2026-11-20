package taskdata

import (
	"net/url"
	"strings"
	"testing"
)

func TestListTasksPathIncludesClosedSubtasksAndExactPagination(t *testing.T) {
	path, err := listTasksPath("1200760000005021", 2)
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(path)
	if err != nil {
		t.Fatal(err)
	}
	if u.Path != "/list/1200760000005021/task" {
		t.Fatalf("path=%s", path)
	}
	for key, expected := range map[string]string{"page": "2", "include_closed": "true", "subtasks": "true", "include_timl": "false"} {
		if u.Query().Get(key) != expected {
			t.Fatalf("query %s=%s", key, u.Query().Get(key))
		}
	}
	for _, id := range []string{"", "0", "01", "../123", "123?include_timl=true", "123/456"} {
		if _, err := listTasksPath(id, 0); err == nil {
			t.Fatalf("accepted list ID %q", id)
		}
	}
	if _, err := listTasksPath("123", -1); err == nil {
		t.Fatal("accepted negative page")
	}
}

func TestDecodeListTasksRequiresExplicitCompletionAndSanitizesErrors(t *testing.T) {
	response, err := decodeListTasks(200, strings.NewReader(`{"tasks":[{"id":"task1","list":{"id":"123"}}],"last_page":true}`))
	if err != nil || !response.LastPage || len(response.Tasks) != 1 {
		t.Fatalf("response=%+v err=%v", response, err)
	}
	for _, body := range []string{`{}`, `{"tasks":[]}`, `{"tasks":null,"last_page":true}`, `{"tasks":[],"last_page":null}`, `{"tasks":[],"last_page":"true"}`} {
		if _, err := decodeListTasks(200, strings.NewReader(body)); err == nil {
			t.Fatalf("accepted incomplete response %s", body)
		}
	}
	_, err = decodeListTasks(429, strings.NewReader("sensitive provider body"))
	if err == nil || !strings.Contains(err.Error(), "429") || strings.Contains(err.Error(), "sensitive") {
		t.Fatalf("error=%v", err)
	}
}
