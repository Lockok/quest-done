ALTER TABLE tasks
	ADD COLUMN IF NOT EXISTS schedule JSONB NULL;

DROP INDEX IF EXISTS idx_tasks_recurring_occurrence;
DROP INDEX IF EXISTS idx_recurring_schedules_active;

ALTER TABLE tasks
	DROP CONSTRAINT IF EXISTS fk_tasks_recurring_schedule;

ALTER TABLE tasks
	DROP COLUMN IF EXISTS recurring_schedule_id,
	DROP COLUMN IF EXISTS occurrence_date;

DROP TABLE IF EXISTS recurring_schedules;
