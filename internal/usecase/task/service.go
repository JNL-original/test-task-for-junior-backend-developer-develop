package task

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Service struct {
	repo   Repository
	logger slog.Logger
	now    func() time.Time
}

func NewService(repo Repository, logger slog.Logger) *Service {
	return &Service{
		repo:   repo,
		logger: logger,
		now:    func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*TaskWithRule, error) {
	normalized, err := validateCreateInput(input)
	if err != nil {
		return nil, err
	}

	now := s.now()

	//Обычная задача без повторений
	if normalized.Recurrence == nil {
		model := &taskdomain.Task{
			Title:       normalized.Title,
			Description: normalized.Description,
			Status:      normalized.Status,
			CreatedAt:   now,
			UpdatedAt:   now,
		}
		var createdTask *taskdomain.Task
		createdTask, err = s.repo.Create(ctx, model)
		if err != nil {
			return nil, err
		}
		return s.enrichTask(ctx, createdTask)
	}

	//Задача с периодичностью
	var createdTask *taskdomain.Task

	err = s.repo.WithinTransaction(ctx, func(txCtx context.Context) error {
		tmplModel := &taskdomain.Template{
			Title:           normalized.Title,
			Description:     normalized.Description,
			Rule:            *normalized.Recurrence,
			LastGeneratedAt: now,
			CreatedAt:       now,
			UpdatedAt:       now,
		}

		tmpl, err := s.repo.CreateTemplate(txCtx, tmplModel)
		if err != nil {
			return err
		}

		if shouldRunOnDate(tmpl.Rule, now) {
			taskModel := &taskdomain.Task{
				TemplateID:  &tmpl.ID,
				Title:       normalized.Title,
				Description: normalized.Description,
				Status:      normalized.Status,
				CreatedAt:   now,
				UpdatedAt:   now,
			}

			createdTask, err = s.repo.Create(txCtx, taskModel)
			if err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return s.enrichTask(ctx, createdTask)
}

func (s *Service) GetByID(ctx context.Context, id int64) (*TaskWithRule, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	task, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.enrichTask(ctx, task)
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*TaskWithRule, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	normalized, err := validateUpdateInput(input)
	if err != nil {
		return nil, err
	}

	existingTask, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	now := s.now()
	var updatedTask *taskdomain.Task

	err = s.repo.WithinTransaction(ctx, func(txCtx context.Context) error {
		// Задача была периодической, а стала НЕпериодической
		if existingTask.TemplateID != nil && normalized.Recurrence == nil {
			tempID := *existingTask.TemplateID
			existingTask.TemplateID = nil
			if err := s.repo.DeleteTemplate(txCtx, tempID); err != nil {
				return err
			}
		} else if existingTask.TemplateID == nil && normalized.Recurrence != nil {
			// Задача была НЕпериодической, а стала периодической
			tmpl, err := s.repo.CreateTemplate(txCtx, &taskdomain.Template{
				Title:           normalized.Title,
				Description:     normalized.Description,
				Rule:            *normalized.Recurrence,
				LastGeneratedAt: now,
				CreatedAt:       now,
				UpdatedAt:       now,
			})
			if err != nil {
				return err
			}
			existingTask.TemplateID = &tmpl.ID
		} else if existingTask.TemplateID != nil && normalized.Recurrence != nil {
			//  Задача уже была периодической и остается такой

			// Если изменился только Status, этот блок будет проигнорирован.
			if existingTask.Title != normalized.Title ||
				existingTask.Description != normalized.Description ||
				normalized.Recurrence != nil {

				oldTmpl, err := s.repo.GetTemplateByID(txCtx, *existingTask.TemplateID)
				if err != nil {
					return err
				}

				if oldTmpl.Title != normalized.Title ||
					oldTmpl.Description != normalized.Description ||
					oldTmpl.Rule != *normalized.Recurrence {

					_, err = s.repo.UpdateTemplate(txCtx, &taskdomain.Template{
						ID:              oldTmpl.ID,
						Title:           normalized.Title,
						Description:     normalized.Description,
						Rule:            *normalized.Recurrence,
						LastGeneratedAt: now,
						UpdatedAt:       now,
					})
					if err != nil {
						return err
					}

					// Специальный случай
					if existingTask.Status == taskdomain.StatusDone {
						if !shouldRunOnDate(oldTmpl.Rule, now) && shouldRunOnDate(*normalized.Recurrence, now) {
							_, err := s.repo.Create(txCtx, &taskdomain.Task{
								TemplateID:  existingTask.TemplateID,
								Title:       normalized.Title,
								Description: normalized.Description,
								Status:      taskdomain.StatusNew,
								CreatedAt:   now,
								UpdatedAt:   now,
							})
							if err != nil {
								return err
							}
						}
					}
				}
			}
		}

		existingTask.Title = normalized.Title
		existingTask.Description = normalized.Description
		existingTask.Status = normalized.Status
		existingTask.UpdatedAt = now

		updatedTask, err = s.repo.Update(txCtx, existingTask)
		return err
	})

	if err != nil {
		return nil, err
	}

	return s.enrichTask(ctx, updatedTask)
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]TaskWithRule, error) {
	return s.repo.List(ctx)
}

func (s *Service) CreateTemplate(ctx context.Context, input CreateTemplateInput) (*taskdomain.Template, error) {
	normalized, err := validateCreateTemplateInput(input)
	if err != nil {
		return nil, err
	}

	now := s.now()
	var createdTemplate *taskdomain.Template

	err = s.repo.WithinTransaction(ctx, func(txCtx context.Context) error {
		tmplModel := &taskdomain.Template{
			Title:           normalized.Title,
			Description:     normalized.Description,
			Rule:            normalized.Rule,
			LastGeneratedAt: now,
			CreatedAt:       now,
			UpdatedAt:       now,
		}

		tmpl, err := s.repo.CreateTemplate(txCtx, tmplModel)
		if err != nil {
			return err
		}
		createdTemplate = tmpl

		if shouldRunOnDate(tmpl.Rule, now) {
			taskModel := &taskdomain.Task{
				TemplateID:  &tmpl.ID,
				Title:       tmpl.Title,
				Description: tmpl.Description,
				Status:      taskdomain.StatusNew,
				CreatedAt:   now,
				UpdatedAt:   now,
			}

			_, err = s.repo.Create(txCtx, taskModel)
			if err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return createdTemplate, nil
}

func (s *Service) UpdateTemplate(ctx context.Context, id int64, input UpdateTemplateInput) (*taskdomain.Template, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	normalized, err := validateUpdateTemplateInput(input)
	if err != nil {
		return nil, err
	}

	oldTmpl, err := s.repo.GetTemplateByID(ctx, id)
	if err != nil {
		return nil, err
	}

	now := s.now()
	var updatedTmpl *taskdomain.Template

	err = s.repo.WithinTransaction(ctx, func(txCtx context.Context) error {
		var err error
		updatedTmpl, err = s.repo.UpdateTemplate(txCtx, &taskdomain.Template{
			ID:              id,
			Title:           normalized.Title,
			Description:     normalized.Description,
			Rule:            normalized.Rule,
			LastGeneratedAt: now,
			UpdatedAt:       now,
		})
		if err != nil {
			return err
		}

		if !shouldRunOnDate(oldTmpl.Rule, now) && shouldRunOnDate(normalized.Rule, now) {

			lastTask, err := s.repo.GetLastTaskByTemplateID(txCtx, id)
			if err != nil {
				return err
			}

			if lastTask == nil || lastTask.Status == taskdomain.StatusDone {
				_, err = s.repo.Create(txCtx, &taskdomain.Task{
					TemplateID:  &id,
					Title:       normalized.Title,
					Description: normalized.Description,
					Status:      taskdomain.StatusNew,
					CreatedAt:   now,
					UpdatedAt:   now,
				})
				if err != nil {
					return err
				}
			}
		}
		return nil
	})

	return updatedTmpl, err
}

func (s *Service) GetTemplateByID(ctx context.Context, id int64) (*taskdomain.Template, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.GetTemplateByID(ctx, id)
}

func (s *Service) DeleteTemplate(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.DeleteTemplate(ctx, id)
}

func (s *Service) ListTemplates(ctx context.Context) ([]taskdomain.Template, error) {
	return s.repo.ListTemplates(ctx)
}

func (s *Service) ProcessTemplates(ctx context.Context) error {
	templates, err := s.repo.ListTemplates(ctx)
	if err != nil {
		return fmt.Errorf("failed to list templates: %w", err)
	}

	now := s.now()

	for _, tmpl := range templates {
		// чтобы ошибка в одном не остановила генерацию других.
		err := s.repo.WithinTransaction(ctx, func(txCtx context.Context) error {

			lastGen := tmpl.LastGeneratedAt
			if lastGen.IsZero() {
				lastGen = tmpl.CreatedAt
			}
			cursor := time.Date(lastGen.Year(), lastGen.Month(), lastGen.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, 1)
			today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

			for !cursor.After(today) {
				if shouldRunOnDate(tmpl.Rule, cursor) {
					_, err := s.repo.Create(txCtx, &taskdomain.Task{
						TemplateID:  &tmpl.ID,
						Title:       tmpl.Title,
						Description: tmpl.Description,
						Status:      taskdomain.StatusNew,
						CreatedAt:   cursor,
						UpdatedAt:   now,
					})
					if err != nil {
						return err
					}
				}
				cursor = cursor.AddDate(0, 0, 1)
			}

			tmpl.LastGeneratedAt = now
			_, err = s.repo.UpdateTemplate(txCtx, &tmpl)
			return err
		})

		if err != nil {
			s.logger.Error("error processing template %d: %v\n", tmpl.ID, err)
			continue
		}
	}

	return nil
}

func (s *Service) enrichTask(ctx context.Context, task *taskdomain.Task) (*TaskWithRule, error) {
	if task == nil {
		return nil, nil
	}

	var rule *taskdomain.RecurrenceRule
	if task.TemplateID != nil {
		tmpl, err := s.repo.GetTemplateByID(ctx, *task.TemplateID)
		if err != nil {
			return nil, err
		}
		rule = &tmpl.Rule
	}

	return &TaskWithRule{
		Task: task,
		Rule: rule,
	}, nil
}

func validateCreateInput(input CreateInput) (CreateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return CreateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if input.Status == "" {
		input.Status = taskdomain.StatusNew
	}

	if !input.Status.Valid() {
		return CreateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	if input.Recurrence != nil {
		if !input.Recurrence.Valid() {
			return CreateInput{}, fmt.Errorf("%w: invalid recurrence rule", ErrInvalidInput)
		}
	}

	return input, nil
}

func validateUpdateInput(input UpdateInput) (UpdateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return UpdateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if !input.Status.Valid() {
		return UpdateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	if input.Recurrence != nil {
		if !input.Recurrence.Valid() {
			return UpdateInput{}, fmt.Errorf("%w: invalid recurrence rule", ErrInvalidInput)
		}
	}

	return input, nil
}

func validateCreateTemplateInput(input CreateTemplateInput) (CreateTemplateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return CreateTemplateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if !input.Rule.Valid() {
		return CreateTemplateInput{}, fmt.Errorf("%w: invalid recurrence rule", ErrInvalidInput)
	}

	return input, nil
}

func validateUpdateTemplateInput(input UpdateTemplateInput) (UpdateTemplateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return UpdateTemplateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if !input.Rule.Valid() {
		return UpdateTemplateInput{}, fmt.Errorf("%w: invalid recurrence rule", ErrInvalidInput)
	}

	return input, nil
}

func shouldRunOnDate(rule taskdomain.RecurrenceRule, date time.Time) bool {
	switch rule.Type {
	case taskdomain.TypeDaily:
		return true
	case taskdomain.TypeEven:
		return date.Day()%2 == 0
	case taskdomain.TypeOdd:
		return date.Day()%2 != 0
	case taskdomain.TypeMonthly:
		lastDayOfMonth := time.Date(date.Year(), date.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
		targetDay := rule.Day
		if targetDay > lastDayOfMonth {
			targetDay = lastDayOfMonth
		}
		return date.Day() == targetDay
	case taskdomain.TypeYearly:
		// Обработка 29 февраля
		targetMonth := time.Month(rule.Month)
		targetDay := rule.Day

		if targetMonth == time.February && targetDay == 29 {
			// Если не високосный год, переносим на 28-е
			isLeap := date.Year()%4 == 0 && (date.Year()%100 != 0 || date.Year()%400 == 0)
			if !isLeap {
				targetDay = 28
			}
		}
		return date.Month() == targetMonth && date.Day() == targetDay
	default:
		return false
	}
}
