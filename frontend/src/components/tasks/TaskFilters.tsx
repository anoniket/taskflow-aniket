import { X } from 'lucide-react';

import { Button } from '@/components/ui/button';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import type { TaskStatus, User } from '@/types/api';

export interface TaskFiltersValue {
  status?: TaskStatus;
  assignee?: string;
}

interface TaskFiltersProps {
  value: TaskFiltersValue;
  users: User[];
  onChange: (value: TaskFiltersValue) => void;
}

export function TaskFilters({ value, users, onChange }: TaskFiltersProps) {
  const hasFilters = !!(value.status || value.assignee);

  return (
    <div className="mb-4 flex flex-wrap items-center gap-2">
      <Select
        value={value.status ?? 'all'}
        onValueChange={(v) => onChange({ ...value, status: v === 'all' ? undefined : (v as TaskStatus) })}
      >
        <SelectTrigger className="w-[160px]">
          <SelectValue placeholder="Status" />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="all">All statuses</SelectItem>
          <SelectItem value="todo">To do</SelectItem>
          <SelectItem value="in_progress">In progress</SelectItem>
          <SelectItem value="done">Done</SelectItem>
        </SelectContent>
      </Select>

      <Select
        value={value.assignee ?? 'all'}
        onValueChange={(v) => onChange({ ...value, assignee: v === 'all' ? undefined : v })}
      >
        <SelectTrigger className="w-[180px]">
          <SelectValue placeholder="Assignee" />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="all">All assignees</SelectItem>
          {users.map((user) => (
            <SelectItem key={user.id} value={user.id}>
              {user.name}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>

      {hasFilters && (
        <Button
          variant="ghost"
          size="sm"
          onClick={() => onChange({})}
          className="text-muted-foreground"
        >
          <X className="mr-1 h-3 w-3" />
          Clear
        </Button>
      )}
    </div>
  );
}
