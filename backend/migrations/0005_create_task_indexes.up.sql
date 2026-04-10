CREATE INDEX idx_tasks_project_id           ON tasks(project_id);
CREATE INDEX idx_tasks_project_id_status    ON tasks(project_id, status);
CREATE INDEX idx_tasks_assignee_id          ON tasks(assignee_id) WHERE assignee_id IS NOT NULL;
CREATE INDEX idx_tasks_creator_id           ON tasks(creator_id);
