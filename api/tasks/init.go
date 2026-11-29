package tasks

import (
	"github.com/karman-digital/clickup/api/credentials"
	"github.com/karman-digital/clickup/api/tasks/taskdata"
)

func NewTasks(creds *credentials.Credentials) *Tasks {
	data := taskdata.NewTaskDataService(creds)
	return &Tasks{Tasks: data, TaskComments: data, ContextTaskReader: data}
}
