CREATE TABLE IF NOT EXISTS task_templates (
    id BIGSERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    rule_type TEXT NOT NULL,
    rule_day INTEGER,
    rule_month INTEGER,
    last_generated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);


ALTER TABLE tasks ADD COLUMN IF NOT EXISTS template_id BIGINT;

ALTER TABLE tasks
ADD CONSTRAINT fk_tasks_template 
FOREIGN KEY (template_id) 
REFERENCES task_templates(id) 
ON DELETE SET NULL;