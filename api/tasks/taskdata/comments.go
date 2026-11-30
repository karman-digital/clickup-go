package taskdata

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"

	taskmodels "github.com/karman-digital/clickup/models/tasks"
)

var taskIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

func taskCommentsPath(taskID string, cursor taskmodels.CommentCursor) (string, error) {
	if !taskIDPattern.MatchString(taskID) {
		return "", fmt.Errorf("valid ClickUp task ID required")
	}
	path := "/task/" + taskID + "/comment"
	if cursor == (taskmodels.CommentCursor{}) {
		return path, nil
	}
	date, err := strconv.ParseInt(cursor.Date, 10, 64)
	if !validCommentID(cursor.ID) || err != nil || date <= 0 {
		return "", fmt.Errorf("valid ClickUp comment cursor required")
	}
	return path + "?" + (url.Values{"start": {cursor.Date}, "start_id": {cursor.ID}}).Encode(), nil
}

func validCommentID(id string) bool {
	n, err := strconv.ParseUint(id, 10, 64)
	return err == nil && n > 0 && strconv.FormatUint(n, 10) == id
}

func (t *TaskDataService) GetTaskComments(ctx context.Context, taskID string, cursor taskmodels.CommentCursor) ([]taskmodels.Comment, error) {
	path, err := taskCommentsPath(taskID, cursor)
	if err != nil {
		return nil, err
	}
	return t.getComments(ctx, path)
}

func (t *TaskDataService) GetCommentReplies(ctx context.Context, commentID string) ([]taskmodels.Comment, error) {
	path, err := commentReplyPath(commentID)
	if err != nil {
		return nil, err
	}
	return t.getComments(ctx, path)
}

func commentReplyPath(commentID string) (string, error) {
	if !validCommentID(commentID) {
		return "", fmt.Errorf("valid ClickUp parent comment ID required")
	}
	return "/comment/" + commentID + "/reply", nil
}

func (t *TaskDataService) getComments(ctx context.Context, path string) ([]taskmodels.Comment, error) {
	response, err := t.SendRequestWithContext(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, fmt.Errorf("read ClickUp comments: %w", err)
	}
	defer response.Body.Close()
	return decodeComments(response.StatusCode, response.Body)
}

func decodeComments(status int, body io.Reader) ([]taskmodels.Comment, error) {
	if status != http.StatusOK {
		return nil, fmt.Errorf("ClickUp comments returned HTTP %d", status)
	}
	var response struct {
		Comments []taskmodels.Comment `json:"comments"`
	}
	if !readCommentJSON(body, &response) || response.Comments == nil {
		return nil, fmt.Errorf("incomplete ClickUp comments response")
	}
	return response.Comments, nil
}

func (t *TaskDataService) CreateTaskComment(ctx context.Context, taskID, text string, notifyAll bool) (string, error) {
	path, err := taskCommentsPath(taskID, taskmodels.CommentCursor{})
	if err != nil {
		return "", err
	}
	return t.createComment(ctx, path, text, notifyAll)
}

func (t *TaskDataService) CreateCommentReply(ctx context.Context, commentID, text string, notifyAll bool) (string, error) {
	path, err := commentReplyPath(commentID)
	if err != nil {
		return "", err
	}
	return t.createComment(ctx, path, text, notifyAll)
}

func (t *TaskDataService) createComment(ctx context.Context, path, text string, notifyAll bool) (string, error) {
	body, err := json.Marshal(struct {
		Text      string `json:"comment_text"`
		NotifyAll bool   `json:"notify_all"`
	}{Text: text, NotifyAll: notifyAll})
	if err != nil {
		return "", fmt.Errorf("encode ClickUp comment: %w", err)
	}
	response, err := t.SendRequestOnceWithContext(ctx, http.MethodPost, path, body)
	if err != nil {
		return "", taskmodels.ErrCommentOutcomeUnknown
	}
	defer response.Body.Close()
	return decodeCreatedComment(response.StatusCode, response.Body)
}

func decodeCreatedComment(status int, body io.Reader) (string, error) {
	switch {
	case status == http.StatusOK:
		var response struct {
			ID json.Number `json:"id"`
		}
		if readCommentJSON(body, &response) && validCommentID(response.ID.String()) {
			return response.ID.String(), nil
		}
	case status >= 400 && status < 500 && status != http.StatusRequestTimeout:
		return "", fmt.Errorf("ClickUp rejected comment with HTTP %d", status)
	}
	return "", taskmodels.ErrCommentOutcomeUnknown
}

func readCommentJSON(body io.Reader, target any) bool {
	const limit = 8 << 20
	bytes, err := io.ReadAll(io.LimitReader(body, limit+1))
	return err == nil && len(bytes) <= limit && json.Unmarshal(bytes, target) == nil
}
