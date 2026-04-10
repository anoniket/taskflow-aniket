import { CalendarDays, MoreHorizontal, Trash2 } from 'lucide-react';

import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { cn } from '@/lib/utils';
import type { Task, TaskPriority, TaskStatus, User } from '@/types/api';

const PRIORITY_COLORS: Record<TaskPriority, string> = {
  low: 'bg-muted-foreground/30',
  medium: 'bg-primary/60',
  high: 'bg-destructive/70',
};

const dateFormatter = new Intl.DateTimeFormat('en-US', {
  month: 'short',
  day: 'numeric',
  year: 'numeric',
});

interface TaskCardProps {
  task: Task;
  assignee?: User | null;
  onStatusChange: (status: TaskStatus) => void;
  onEdit: () => void;
  onDelete: () => void;
  isUpdating?: boolean;
}

export function TaskCard({ task, assignee, onStatusChange, onEdit, onDelete, isUpdating }: TaskCardProps) {
  return (
    <Card className="transition-colors hover:border-foreground/20">
      <CardContent className="flex flex-col gap-4 p-4 md:flex-row md:items-center md:gap-6">
        <div className="flex items-start gap-3 md:flex-1">
          <span
            className={cn('mt-2 h-2 w-2 shrink-0 rounded-full', PRIORITY_COLORS[task.priority])}
            aria-label={`${task.priority} priority`}
          />
          <div className="min-w-0 flex-1 cursor-pointer" onClick={onEdit}>
            <h3 className="truncate text-base font-medium">{task.title}</h3>
            {task.description && (
              <p className="mt-1 line-clamp-1 text-sm text-muted-foreground">{task.description}</p>
            )}
            <div className="mt-2 flex flex-wrap items-center gap-3 text-xs text-muted-foreground">
              {assignee && (
                <span className="inline-flex items-center gap-1">
                  <span className="inline-block h-1.5 w-1.5 rounded-full bg-primary/60" />
                  {assignee.name}
                </span>
              )}
              {task.due_date && (
                <span className="inline-flex items-center gap-1">
                  <CalendarDays className="h-3 w-3" />
                  {dateFormatter.format(new Date(task.due_date))}
                </span>
              )}
            </div>
          </div>
        </div>

        <div className="flex items-center gap-2 md:gap-3">
          <Select
            value={task.status}
            onValueChange={(v) => onStatusChange(v as TaskStatus)}
            disabled={isUpdating}
          >
            <SelectTrigger className="w-[140px]">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="todo">To do</SelectItem>
              <SelectItem value="in_progress">In progress</SelectItem>
              <SelectItem value="done">Done</SelectItem>
            </SelectContent>
          </Select>

          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <Button variant="ghost" size="icon" aria-label="Task actions">
                <MoreHorizontal className="h-4 w-4" />
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              <DropdownMenuItem onClick={onEdit}>Edit</DropdownMenuItem>
              <DropdownMenuSeparator />
              <DropdownMenuItem onClick={onDelete} className="text-destructive focus:text-destructive">
                <Trash2 className="mr-2 h-4 w-4" />
                Delete
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      </CardContent>
    </Card>
  );
}
