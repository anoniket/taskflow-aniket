import { ArrowLeft, ListTodo, Plus } from 'lucide-react';
import { useState } from 'react';
import { Link, useParams, useSearchParams } from 'react-router-dom';
import { toast } from 'sonner';

import { EmptyState } from '@/components/states/EmptyState';
import { ErrorState } from '@/components/states/ErrorState';
import { LoadingState } from '@/components/states/LoadingState';
import { TaskDialog } from '@/components/tasks/TaskDialog';
import { TaskFilters, type TaskFiltersValue } from '@/components/tasks/TaskFilters';
import { TaskList } from '@/components/tasks/TaskList';
import { Button } from '@/components/ui/button';
import { Skeleton } from '@/components/ui/skeleton';
import { useProject } from '@/hooks/useProjects';
import { useDeleteTask, useProjectTasks, useUpdateTaskStatus } from '@/hooks/useTasks';
import { useUsers } from '@/hooks/useUsers';
import type { Task, TaskStatus } from '@/types/api';

export function ProjectDetailPage() {
  const { id } = useParams<{ id: string }>();
  const [searchParams, setSearchParams] = useSearchParams();
  const [dialogOpen, setDialogOpen] = useState(false);
  const [editingTask, setEditingTask] = useState<Task | null>(null);

  const filters: TaskFiltersValue = {
    status: (searchParams.get('status') as TaskStatus | null) ?? undefined,
    assignee: searchParams.get('assignee') ?? undefined,
  };
  const hasActiveFilters = !!(filters.status || filters.assignee);

  const project = useProject(id);
  const tasks = useProjectTasks(id, filters);
  const users = useUsers();
  const updateStatus = useUpdateTaskStatus(id ?? '');
  const deleteTask = useDeleteTask(id ?? '');

  const setFilters = (next: TaskFiltersValue) => {
    const params = new URLSearchParams();
    if (next.status) params.set('status', next.status);
    if (next.assignee) params.set('assignee', next.assignee);
    setSearchParams(params, { replace: true });
  };

  const openNewTask = () => {
    setEditingTask(null);
    setDialogOpen(true);
  };

  const openEditTask = (task: Task) => {
    setEditingTask(task);
    setDialogOpen(true);
  };

  const handleDelete = (task: Task) => {
    if (!window.confirm(`Delete "${task.title}"? This cannot be undone.`)) return;
    deleteTask.mutate(task.id, {
      onSuccess: () => toast.success('Task deleted'),
      onError: () => toast.error('Failed to delete task'),
    });
  };

  const handleStatusChange = (taskId: string, status: TaskStatus) => {
    updateStatus.mutate({ id: taskId, status });
  };

  if (!id) {
    return <ErrorState title="Invalid project" message="No project ID in the URL." />;
  }

  return (
    <div>
      <Button asChild variant="ghost" size="sm" className="-ml-3 mb-2">
        <Link to="/projects">
          <ArrowLeft className="mr-1 h-4 w-4" />
          Back to projects
        </Link>
      </Button>

      <div className="mb-6 flex flex-col items-start justify-between gap-4 md:flex-row md:items-center">
        <div className="min-w-0 flex-1">
          {project.isLoading ? (
            <Skeleton className="h-8 w-64" />
          ) : project.isError ? (
            <h1 className="text-3xl font-semibold tracking-tight text-muted-foreground">
              Project unavailable
            </h1>
          ) : project.data ? (
            <>
              <h1 className="truncate text-3xl font-semibold tracking-tight">{project.data.name}</h1>
              {project.data.description && (
                <p className="mt-1 text-sm text-muted-foreground">{project.data.description}</p>
              )}
            </>
          ) : null}
        </div>
        <Button onClick={openNewTask} disabled={project.isError}>
          <Plus className="mr-2 h-4 w-4" />
          New task
        </Button>
      </div>

      {project.isError && (
        <ErrorState
          message={project.error?.message ?? 'Could not load project.'}
          onRetry={() => project.refetch()}
        />
      )}

      {project.data && (
        <>
          <TaskFilters value={filters} users={users.data?.users ?? []} onChange={setFilters} />

          {tasks.isLoading && <LoadingState message="Loading tasks…" />}

          {tasks.isError && (
            <ErrorState
              message={tasks.error?.message ?? 'Could not load tasks.'}
              onRetry={() => tasks.refetch()}
            />
          )}

          {tasks.data && tasks.data.tasks.length === 0 && (
            <EmptyState
              icon={ListTodo}
              title={hasActiveFilters ? 'No tasks match your filters' : 'No tasks yet'}
              description={
                hasActiveFilters
                  ? 'Try clearing the filters to see all tasks in this project.'
                  : 'Create your first task to start tracking work.'
              }
              action={hasActiveFilters ? undefined : { label: 'New task', onClick: openNewTask }}
            />
          )}

          {tasks.data && tasks.data.tasks.length > 0 && (
            <TaskList
              tasks={tasks.data.tasks}
              users={users.data?.users ?? []}
              onStatusChange={handleStatusChange}
              onEdit={openEditTask}
              onDelete={handleDelete}
              updatingTaskId={updateStatus.variables?.id ?? null}
            />
          )}
        </>
      )}

      <TaskDialog
        open={dialogOpen}
        onOpenChange={setDialogOpen}
        projectId={id}
        users={users.data?.users ?? []}
        task={editingTask}
      />
    </div>
  );
}
