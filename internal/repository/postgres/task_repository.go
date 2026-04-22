package postgres

import (
	"context"
	"errors"

	taskusecase "example.com/taskservice/internal/usecase/task"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
       INSERT INTO tasks (template_id, title, description, status, created_at, updated_at)
       VALUES ($1, $2, $3, $4, $5, $6)
       RETURNING id, template_id, title, description, status, created_at, updated_at
    `

	row := r.db(ctx).QueryRow(ctx, query,
		task.TemplateID,
		task.Title,
		task.Description,
		task.Status,
		task.CreatedAt,
		task.UpdatedAt,
	)
	return scanTask(row)
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	const query = `
       SELECT id, template_id, title, description, status, created_at, updated_at
       FROM tasks
       WHERE id = $1
    `

	row := r.db(ctx).QueryRow(ctx, query, id)
	found, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}
		return nil, err
	}
	return found, nil
}

func (r *Repository) Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
       UPDATE tasks
       SET template_id = $1,
          title = $2,
          description = $3,
          status = $4,
          updated_at = $5
       WHERE id = $6
       RETURNING id, template_id, title, description, status, created_at, updated_at
    `

	row := r.db(ctx).QueryRow(ctx, query,
		task.TemplateID,
		task.Title,
		task.Description,
		task.Status,
		task.UpdatedAt,
		task.ID,
	)
	updated, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}
		return nil, err
	}
	return updated, nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM tasks WHERE id = $1`

	result, err := r.db(ctx).Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return taskdomain.ErrNotFound
	}

	return nil
}

func (r *Repository) List(ctx context.Context) ([]taskusecase.TaskWithRule, error) {
	const query = `
       SELECT 
           t.id, t.template_id, t.title, t.description, t.status, t.created_at, t.updated_at,
           tm.rule_type, tm.rule_day, tm.rule_month
       FROM tasks t
       LEFT JOIN task_templates tm ON t.template_id = tm.id
       ORDER BY t.id DESC
    `

	rows, err := r.db(ctx).Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results := make([]taskusecase.TaskWithRule, 0)
	for rows.Next() {
		var task taskdomain.Task
		var ruleType *string
		var ruleDay, ruleMonth *int

		err := rows.Scan(
			&task.ID, &task.TemplateID, &task.Title, &task.Description, &task.Status, &task.CreatedAt, &task.UpdatedAt,
			&ruleType, &ruleDay, &ruleMonth,
		)
		if err != nil {
			return nil, err
		}

		item := taskusecase.TaskWithRule{Task: &task}

		if ruleType != nil {
			item.Rule = &taskdomain.RecurrenceRule{
				Type:  taskdomain.RecurrenceType(*ruleType),
				Day:   ptrToInt(ruleDay),
				Month: ptrToInt(ruleMonth),
			}
		}

		results = append(results, item)
	}
	return results, rows.Err()
}

func ptrToInt(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

func (r *Repository) GetLastTaskByTemplateID(ctx context.Context, templateID int64) (*taskdomain.Task, error) {
	const query = `
       SELECT id, template_id, title, description, status, created_at, updated_at
       FROM tasks
       WHERE template_id = $1
       ORDER BY created_at DESC
       LIMIT 1
    `

	row := r.db(ctx).QueryRow(ctx, query, templateID)

	task, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return task, nil
}

type taskScanner interface {
	Scan(dest ...any) error
}

func scanTask(scanner taskScanner) (*taskdomain.Task, error) {
	var (
		task   taskdomain.Task
		status string
	)

	if err := scanner.Scan(
		&task.ID,
		&task.TemplateID,
		&task.Title,
		&task.Description,
		&status,
		&task.CreatedAt,
		&task.UpdatedAt,
	); err != nil {
		return nil, err
	}

	task.Status = taskdomain.Status(status)
	return &task, nil
}

type pgxExecutor interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
}

// Возвратит либо транзакцию, либо pool, в зависимости от контекста
func (r *Repository) db(ctx context.Context) pgxExecutor {
	if tx, ok := ctx.Value("tx_key").(pgx.Tx); ok {
		return tx
	}
	return r.pool
}

func (r *Repository) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}

	ctxWithTx := context.WithValue(ctx, "tx_key", tx)

	err = fn(ctxWithTx)

	if err != nil {
		tx.Rollback(ctx)
		return err
	}
	return tx.Commit(ctx)
}
