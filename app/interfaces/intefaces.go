package clickupintefaces

import (
	"context"
	workspaces "github.com/karman-digital/clickup/api/workspaces"

	foldermodels "github.com/karman-digital/clickup/models/folders"
	listmodels "github.com/karman-digital/clickup/models/lists"
	sharedmodels "github.com/karman-digital/clickup/models/shared"
	taskmodels "github.com/karman-digital/clickup/models/tasks"
	timetrackingmodels "github.com/karman-digital/clickup/models/timetracking"
)

type Folders interface {
	ListFolders(context.Context, string, bool) ([]foldermodels.Folder, error)
	GetFolder(context.Context, string) (foldermodels.Folder, error)
	ListFolderTemplates(context.Context, string) ([]foldermodels.FolderTemplate, error)
	MoveFolder(context.Context, string, string) error
	CreateFolderFromTemplate(context.Context, string, string, foldermodels.CreateFromTemplateBody) (foldermodels.Folder, error)
}

type TimeEntry interface {
	GetTimeEntryHistory(id string) (timetrackingmodels.TimeTrackHistoryResponse, error)
	GetTimeEntries(context.Context, timetrackingmodels.TimeEntryQuery) (timetrackingmodels.TimeEntriesResponse, error)
	GetTimeEntry(context.Context, string) (timetrackingmodels.TimeEntryRecordResponse, error)
	CreateTimeEntry(timeEntry timetrackingmodels.TimeEntry, opts ...sharedmodels.GetOptions) (timetrackingmodels.TimeEntryResponse, error)
	DeleteTimeEntry(id string) error
}

type Workspaces interface {
	GetWorkspaceUserIDs(context.Context) ([]string, error)
	GetWorkspaceUsers(context.Context) ([]workspaces.WorkspaceUser, error)
}

type Tasks interface {
	GetListTasks(context.Context, string, int) (taskmodels.TasksResponse, error)
	GetTask(taskID string, opts ...taskmodels.GetTaskOptions) (taskmodels.TaskGetResponse, error)
	CreateTask(listId string, task taskmodels.TaskPostBody) (taskmodels.TaskGetResponse, error)
}

type Lists interface {
	GetList(string) (listmodels.List, error)
	GetFolderlessLists(string, bool) ([]listmodels.List, error)
	CreateList(folderId string, body listmodels.ListCreationBody) (listmodels.List, error)
	CreateFolderlessList(spaceId string, body listmodels.ListCreationBody) (listmodels.List, error)
	CreateFolderlessListFromTemplate(spaceId string, templateId string, body listmodels.ListCreationBody) (listmodels.List, error)
	CreateListFromTemplate(folderId string, templateId string, body listmodels.ListCreationBody) (listmodels.List, error)
}

type ContextTaskReader interface {
	GetTaskWithContext(context.Context, string) (taskmodels.TaskGetResponse, error)
}

type TaskComments interface {
	GetTaskComments(context.Context, string, taskmodels.CommentCursor) ([]taskmodels.Comment, error)
	GetCommentReplies(context.Context, string) ([]taskmodels.Comment, error)
	CreateTaskComment(context.Context, string, string, bool) (string, error)
	CreateCommentReply(context.Context, string, string, bool) (string, error)
}
