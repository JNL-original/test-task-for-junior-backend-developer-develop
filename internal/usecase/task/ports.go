package task

import (
	"context"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Repository interface {
	Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	GetByID(ctx context.Context, id int64) (*taskdomain.Task, error)
	Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]TaskWithRule, error)
	GetLastTaskByTemplateID(ctx context.Context, templateID int64) (*taskdomain.Task, error)

	CreateTemplate(ctx context.Context, tmpl *taskdomain.Template) (*taskdomain.Template, error)
	GetTemplateByID(ctx context.Context, id int64) (*taskdomain.Template, error)
	UpdateTemplate(ctx context.Context, tmpl *taskdomain.Template) (*taskdomain.Template, error)
	DeleteTemplate(ctx context.Context, id int64) error
	ListTemplates(ctx context.Context) ([]taskdomain.Template, error)

	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

type Usecase interface {
	Create(ctx context.Context, input CreateInput) (*TaskWithRule, error)
	GetByID(ctx context.Context, id int64) (*TaskWithRule, error)
	Update(ctx context.Context, id int64, input UpdateInput) (*TaskWithRule, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]TaskWithRule, error)

	CreateTemplate(ctx context.Context, input CreateTemplateInput) (*taskdomain.Template, error)
	GetTemplateByID(ctx context.Context, id int64) (*taskdomain.Template, error)
	UpdateTemplate(ctx context.Context, id int64, input UpdateTemplateInput) (*taskdomain.Template, error)
	DeleteTemplate(ctx context.Context, id int64) error
	ListTemplates(ctx context.Context) ([]taskdomain.Template, error)
}

type CreateInput struct {
	Title       string
	Description string
	Status      taskdomain.Status
	Recurrence  *taskdomain.RecurrenceRule
}

type UpdateInput struct {
	Title       string
	Description string
	Status      taskdomain.Status
	Recurrence  *taskdomain.RecurrenceRule
}

type CreateTemplateInput struct {
	Title       string
	Description string
	Rule        taskdomain.RecurrenceRule
}

type UpdateTemplateInput struct {
	Title       string
	Description string
	Rule        taskdomain.RecurrenceRule
}

type TaskWithRule struct {
	Task *taskdomain.Task
	Rule *taskdomain.RecurrenceRule
}
