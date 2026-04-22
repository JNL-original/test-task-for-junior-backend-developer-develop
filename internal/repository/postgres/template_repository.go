package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
	"github.com/jackc/pgx/v5"
)

func (r *Repository) ListTemplates(ctx context.Context) ([]taskdomain.Template, error) {
	const query = `
       SELECT id, title, description, rule_type, rule_day, rule_month, last_generated_at, created_at, updated_at
       FROM task_templates
       ORDER BY id ASC
    `

	rows, err := r.db(ctx).Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch templates: %w", err)
	}
	defer rows.Close()

	var templates []taskdomain.Template
	for rows.Next() {
		tmpl, err := scanTemplate(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan template: %w", err)
		}
		templates = append(templates, *tmpl)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error during templates iteration: %w", err)
	}

	return templates, nil
}

func (r *Repository) CreateTemplate(ctx context.Context, tmpl *taskdomain.Template) (*taskdomain.Template, error) {
	const query = `
       INSERT INTO task_templates (
           title, 
           description, 
           rule_type, 
           rule_day, 
           rule_month, 
           last_generated_at, 
           created_at, 
           updated_at
       )
       VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
       RETURNING id, created_at, updated_at
    `

	now := time.Now().UTC()

	err := r.db(ctx).QueryRow(ctx, query,
		tmpl.Title,
		tmpl.Description,
		tmpl.Rule.Type,
		tmpl.Rule.Day,
		tmpl.Rule.Month,
		tmpl.LastGeneratedAt,
		now,
		now,
	).Scan(&tmpl.ID, &tmpl.CreatedAt, &tmpl.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to insert task template: %w", err)
	}

	return tmpl, nil
}

func (r *Repository) GetTemplateByID(ctx context.Context, id int64) (*taskdomain.Template, error) {
	const query = `
       SELECT 
           id, 
           title, 
           description, 
           rule_type, 
           rule_day, 
           rule_month, 
           last_generated_at, 
           created_at, 
           updated_at
       FROM task_templates
       WHERE id = $1
    `

	row := r.db(ctx).QueryRow(ctx, query, id)
	return scanTemplate(row)
}
func (r *Repository) UpdateTemplate(ctx context.Context, tmpl *taskdomain.Template) (*taskdomain.Template, error) {
	const query = `
       UPDATE task_templates
       SET title = $1,
           description = $2,
           rule_type = $3,
           rule_day = $4,
           rule_month = $5,
           last_generated_at = $6,
           updated_at = $7
       WHERE id = $8
       RETURNING id, title, description, rule_type, rule_day, rule_month, last_generated_at, created_at, updated_at
    `

	row := r.db(ctx).QueryRow(ctx, query,
		tmpl.Title,
		tmpl.Description,
		tmpl.Rule.Type,
		tmpl.Rule.Day,
		tmpl.Rule.Month,
		tmpl.LastGeneratedAt,
		time.Now().UTC(),
		tmpl.ID,
	)
	updated, err := scanTemplate(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrTemplateNotFound
		}
		return nil, fmt.Errorf("failed to scan updated template: %w", err)
	}

	return updated, nil
}
func (r *Repository) DeleteTemplate(ctx context.Context, id int64) error {
	const query = `DELETE FROM task_templates WHERE id = $1`

	result, err := r.db(ctx).Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete template: %w", err)
	}

	if result.RowsAffected() == 0 {
		return taskdomain.ErrTemplateNotFound
	}

	return nil
}

func scanTemplate(scanner taskScanner) (*taskdomain.Template, error) {
	var t taskdomain.Template
	err := scanner.Scan(
		&t.ID,
		&t.Title,
		&t.Description,
		&t.Rule.Type,
		&t.Rule.Day,
		&t.Rule.Month,
		&t.LastGeneratedAt,
		&t.CreatedAt,
		&t.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrTemplateNotFound
		}
		return nil, fmt.Errorf("scan template error: %w", err)
	}

	return &t, nil
}
