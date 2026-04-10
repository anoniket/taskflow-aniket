import { TaskCard } from '@/components/tasks/TaskCard';
import type { Task, TaskStatus, User } from '@/types/api';

interface TaskListProps {
  tasks: Task[];
  users: User[];
  onStatusChange: (taskId: string, status: TaskStatus) => void;
  onEdit: (task: Task) => void;
  onDelete: (task: Task) => void;
  updatingTaskId?: string | null;
}

export function TaskList({ tasks, users, onStatusChange, onEdit, onDelete, updatingTaskId }: TaskListProps) {
  const usersById = new Map(users.map((u) => [u.id, u]));
  return (
    <div className="space-y-3">
      {tasks.map((task) => (
        <TaskCard
          key={task.id}
          task={task}
          assignee={task.assignee_id ? usersById.get(task.assignee_id) ?? null : null}
          onStatusChange={(status) => onStatusChange(task.id, status)}
          onEdit={() => onEdit(task)}
          onDelete={() => onDelete(task)}
          isUpdating={updatingTaskId === task.id}
        />
      ))}
    </div>
  );
}
