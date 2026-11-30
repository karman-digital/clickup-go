package taskdata

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"

	tasks "github.com/karman-digital/clickup/models/tasks"
)

func TestTaskCommentsPairCursorAndProtectPath(t *testing.T) {
	path, err := taskCommentsPath("1242pwmb8ht", tasks.CommentCursor{Date: "1785506626880", ID: "458"})
	u, parseErr := url.Parse(path)
	if err != nil || parseErr != nil || u.Path != "/task/1242pwmb8ht/comment" ||
		u.Query().Get("start") != "1785506626880" || u.Query().Get("start_id") != "458" {
		t.Fatalf("path=%q err=%v parseErr=%v", path, err, parseErr)
	}
	for _, cursor := range []tasks.CommentCursor{{Date: "1"}, {ID: "458"}, {ID: "458", Date: "-1"}} {
		if _, err := taskCommentsPath("task", cursor); err == nil {
			t.Fatalf("accepted invalid cursor %+v", cursor)
		}
	}
	if _, err := taskCommentsPath("../task", tasks.CommentCursor{}); err == nil {
		t.Fatal("accepted invalid task path")
	}
}

func TestDecodeCommentsDistinguishesEmptyAndIncomplete(t *testing.T) {
	empty, err := decodeComments(200, strings.NewReader(`{"comments":[]}`))
	if err != nil || empty == nil || len(empty) != 0 {
		t.Fatalf("empty=%v err=%v", empty, err)
	}
	body := `{"comments":[{"id":"458","date":"1785506626880","comment_text":"literal <img>","user":{"id":49169656,"username":"Reviewer","email":"source@example.com"},"reply_count":2}]}`
	rows, err := decodeComments(200, strings.NewReader(body))
	if err != nil || len(rows) != 1 || rows[0].ID != "458" || rows[0].Date != "1785506626880" ||
		rows[0].Text == nil || *rows[0].Text != "literal <img>" || rows[0].User.Username != "Reviewer" || rows[0].User.ID != 49169656 ||
		rows[0].ReplyCount == nil || *rows[0].ReplyCount != 2 {
		t.Fatalf("rows=%+v err=%v", rows, err)
	}
	for _, body := range []string{`{}`, `{"comments":null}`, `{"comments":[]}{broken}`, `{"comments":[{"date":5}]}`} {
		if _, err := decodeComments(200, strings.NewReader(body)); err == nil {
			t.Fatalf("accepted incomplete response %s", body)
		}
	}
	_, err = decodeComments(429, strings.NewReader("private payload"))
	if err == nil || !strings.Contains(err.Error(), "429") || strings.Contains(err.Error(), "private") {
		t.Fatalf("err=%v", err)
	}
}

func TestDecodeCreatedCommentRequiresConfirmedIdentity(t *testing.T) {
	for _, body := range []string{`{"id":"1200760000207000","hist_id":"123","date":1785506626880}`, `{"id":1200760000207000}`} {
		id, err := decodeCreatedComment(http.StatusOK, strings.NewReader(body))
		if err != nil || id != "1200760000207000" {
			t.Fatalf("acknowledgment=%s id=%q err=%v", body, id, err)
		}
	}
	for _, body := range []string{`{"id":0}`, `{"id":-1}`, `{"id":1.25}`, `{"id":"3e4"}`} {
		if _, err := decodeCreatedComment(http.StatusOK, strings.NewReader(body)); !errors.Is(err, tasks.ErrCommentOutcomeUnknown) {
			t.Fatalf("invalid acknowledgment=%s err=%v", body, err)
		}
	}
	for _, status := range []int{http.StatusOK, http.StatusRequestTimeout, http.StatusBadGateway, http.StatusTemporaryRedirect} {
		_, err := decodeCreatedComment(status, strings.NewReader(`{"private":"payload"}`))
		if !errors.Is(err, tasks.ErrCommentOutcomeUnknown) {
			t.Fatalf("status=%d err=%v", status, err)
		}
	}
	_, err := decodeCreatedComment(400, strings.NewReader("private payload"))
	if err == nil || errors.Is(err, tasks.ErrCommentOutcomeUnknown) || strings.Contains(err.Error(), "private") {
		t.Fatalf("err=%v", err)
	}
}

func TestCommentMentionsUseStructuredTags(t *testing.T) {
	rows, err := decodeComments(200, strings.NewReader(`{"comments":[{"comment_text":"@CF Bot","comment":[{"text":"@CF Bot"},{"type":"tag","user":{"id":49169656}}]}]}`))
	if err != nil || len(rows) != 1 || len(rows[0].Fragments) != 2 || rows[0].Fragments[0].Type == "tag" ||
		rows[0].Fragments[1].Type != "tag" || rows[0].Fragments[1].User.ID != 49169656 {
		t.Fatalf("rows=%+v err=%v", rows, err)
	}
}

func TestCommentReplyPath(t *testing.T) {
	path, err := commentReplyPath("1200760000207398")
	if err != nil || path != "/comment/1200760000207398/reply" {
		t.Fatalf("path=%q err=%v", path, err)
	}
	if _, err := commentReplyPath("458/../459"); err == nil {
		t.Fatal("accepted invalid parent path")
	}
}

func TestCommentLinkKeepsDestination(t *testing.T) {
	rows, err := decodeComments(200, strings.NewReader(`{"comments":[{"comment_text":"Recording","comment":[{"text":"Recording","attributes":{"link":"https://drive.google.com/file/d/abc/view"}}]}]}`))
	if err != nil || rows[0].Fragments[0].Attributes.Link != "https://drive.google.com/file/d/abc/view" {
		t.Fatalf("link lost: %v", err)
	}
}
