package taskdata

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/karman-digital/clickup/api/shared"
	taskmodels "github.com/karman-digital/clickup/models/tasks"
)

func (t *TaskDataService) GetTaskWithContext(ctx context.Context, taskID string) (taskmodels.TaskGetResponse, error) {
	if !taskIDPattern.MatchString(taskID) {
		return taskmodels.TaskGetResponse{}, shared.ErrResourceNotFound
	}
	response, err := t.SendRequestWithContext(ctx, http.MethodGet, "/task/"+taskID, nil)
	if err != nil {
		return taskmodels.TaskGetResponse{}, fmt.Errorf("read ClickUp task: %w", err)
	}
	defer response.Body.Close()
	return decodeDirectTask(response.StatusCode, response.Body, taskID)
}

func decodeDirectTask(status int, body io.Reader, taskID string) (taskmodels.TaskGetResponse, error) {
	if status == http.StatusNotFound {
		return taskmodels.TaskGetResponse{}, shared.ErrResourceNotFound
	}
	if status == http.StatusUnauthorized {
		var rejection struct {
			Code string `json:"ECODE"`
		}
		// ClickUp reports an unknown or out-of-scope task as a team access error.
		if json.NewDecoder(io.LimitReader(body, 4096)).Decode(&rejection) == nil && rejection.Code == "OAUTH_027" {
			return taskmodels.TaskGetResponse{}, shared.ErrResourceNotFound
		}
	}
	if status != http.StatusOK {
		return taskmodels.TaskGetResponse{}, fmt.Errorf("ClickUp task returned HTTP %d", status)
	}
	const maxBytes = 8 << 20
	var task taskmodels.TaskGetResponse
	data, err := io.ReadAll(io.LimitReader(body, maxBytes+1))
	if err != nil || len(data) > maxBytes || json.Unmarshal(data, &task) != nil ||
		task.ID == "" || task.ID != taskID || task.List.ID == "" || task.Archived == nil {
		return taskmodels.TaskGetResponse{}, fmt.Errorf("incomplete or mismatched ClickUp task")
	}
	return task, nil
}
