package tasks

import clickupintefaces "github.com/karman-digital/clickup/app/interfaces"

type Tasks struct {
	clickupintefaces.Tasks
	clickupintefaces.TaskComments
	clickupintefaces.ContextTaskReader
}
