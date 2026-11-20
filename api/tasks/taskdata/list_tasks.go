package taskdata

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"

	taskmodels "github.com/karman-digital/clickup/models/tasks"
)

func listTasksPath(listID string, page int) (string, error) {
	id, err := strconv.ParseUint(listID, 10, 64)
	if err != nil || id == 0 || strconv.FormatUint(id, 10) != listID || page < 0 {
		return "", fmt.Errorf("valid ClickUp list ID and nonnegative page required")
	}
	query := url.Values{"page": {strconv.Itoa(page)}, "include_closed": {"true"}, "subtasks": {"true"}, "include_timl": {"false"}}
	return "/list/" + url.PathEscape(listID) + "/task?" + query.Encode(), nil
}

func (t *TaskDataService) GetListTasks(ctx context.Context, listID string, page int) (taskmodels.TasksResponse, error) {
	path, err := listTasksPath(listID, page)
	if err != nil {
		return taskmodels.TasksResponse{}, err
	}
	response, err := t.SendRequestWithContext(ctx, http.MethodGet, path, nil)
	if err != nil {
		return taskmodels.TasksResponse{}, fmt.Errorf("read ClickUp list tasks: %w", err)
	}
	defer response.Body.Close()
	return decodeListTasks(response.StatusCode, response.Body)
}

func decodeListTasks(status int, body io.Reader) (taskmodels.TasksResponse, error) {
	if status != http.StatusOK {
		return taskmodels.TasksResponse{}, fmt.Errorf("ClickUp list tasks returned HTTP %d", status)
	}
	var response struct {
		Tasks    *[]taskmodels.TaskGetResponse `json:"tasks"`
		LastPage *bool                         `json:"last_page"`
	}
	if err := json.NewDecoder(body).Decode(&response); err != nil {
		return taskmodels.TasksResponse{}, fmt.Errorf("invalid ClickUp list tasks response")
	}
	if response.Tasks == nil || response.LastPage == nil {
		return taskmodels.TasksResponse{}, fmt.Errorf("incomplete ClickUp list tasks response")
	}
	return taskmodels.TasksResponse{Tasks: *response.Tasks, LastPage: *response.LastPage}, nil
}
