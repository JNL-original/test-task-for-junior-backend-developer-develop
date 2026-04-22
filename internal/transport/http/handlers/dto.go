package handlers

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type taskMutationDTO struct {
	Title       string                     `json:"title"`
	Description string                     `json:"description"`
	Status      taskdomain.Status          `json:"status"`
	Recurrence  *taskdomain.RecurrenceRule `json:"recurrence,omitempty"`
}

type taskDTO struct {
	ID          int64              `json:"id"`
	Title       string             `json:"title"`
	Description string             `json:"description"`
	Status      taskdomain.Status  `json:"status"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
	Recurrence  *taskRecurrenceDTO `json:"recurrence,omitempty"`
}

type taskRecurrenceDTO struct {
	TemplateID int64                     `json:"template_id"`
	Rule       taskdomain.RecurrenceRule `json:"rule"`
}

func newTaskDTO(t *taskdomain.Task, rule *taskdomain.RecurrenceRule) taskDTO {
	dto := taskDTO{
		ID:          t.ID,
		Title:       t.Title,
		Description: t.Description,
		Status:      t.Status,
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
	}

	if t.TemplateID != nil && rule != nil {
		dto.Recurrence = &taskRecurrenceDTO{
			TemplateID: *t.TemplateID,
			Rule:       *rule,
		}
	}

	return dto
}

type templateMutationDTO struct {
	Title       string                    `json:"title"`
	Description string                    `json:"description"`
	Rule        taskdomain.RecurrenceRule `json:"rule"`
}

type templateDTO struct {
	ID              int64                     `json:"id"`
	Title           string                    `json:"title"`
	Description     string                    `json:"description"`
	Rule            taskdomain.RecurrenceRule `json:"rule"`
	LastGeneratedAt time.Time                 `json:"last_generated_at"`
	CreatedAt       time.Time                 `json:"created_at"`
	UpdatedAt       time.Time                 `json:"updated_at"`
}

func newTemplateDTO(t *taskdomain.Template) templateDTO {
	return templateDTO{
		ID:              t.ID,
		Title:           t.Title,
		Description:     t.Description,
		Rule:            t.Rule,
		LastGeneratedAt: t.LastGeneratedAt,
		CreatedAt:       t.CreatedAt,
		UpdatedAt:       t.UpdatedAt,
	}
}
