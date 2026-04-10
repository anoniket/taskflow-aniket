import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';

import { api } from '@/lib/api';
import { projectKeys } from '@/hooks/useProjects';
import type {
  CreateTaskRequest,
  PaginatedTasks,
  Task,
  TaskStatus,
  UpdateTaskRequest,
} from '@/types/api';

export interface TaskFilters {
  status?: TaskStatus;
  assignee?: string;
  page?: number;
  limit?: number;
}

const tasksKey = (projectId: string) => ['projects', projectId, 'tasks'] as const;
const tasksKeyWithFilters = (projectId: string, filters: TaskFilters) =>
  [...tasksKey(projectId), filters] as const;

/**
 * Filterable task list. Cache key includes filters so different filter
 * combinations cache independently and can be invalidated together via
 * the shared prefix ['projects', projectId, 'tasks'].
 */
export function useProjectTasks(projectId: string | undefined, filters: TaskFilters = {}) {
  return useQuery({
    queryKey: projectId
      ? tasksKeyWithFilters(projectId, filters)
      : ['projects', 'tasks', 'disabled'],
    queryFn: () =>
      api.get<PaginatedTasks>(`/projects/${projectId}/tasks`, {
        status: filters.status,
        assignee: filters.assignee,
        page: filters.page ?? 1,
        limit: filters.limit ?? 50,
      }),
    enabled: !!projectId,
  });
}

export function useCreateTask(projectId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (data: CreateTaskRequest) =>
      api.post<Task>(`/projects/${projectId}/tasks`, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: tasksKey(projectId) });
      queryClient.invalidateQueries({ queryKey: projectKeys.stats(projectId) });
    },
  });
}

export function useUpdateTask(projectId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: UpdateTaskRequest }) =>
      api.patch<Task>(`/tasks/${id}`, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: tasksKey(projectId) });
      queryClient.invalidateQueries({ queryKey: projectKeys.stats(projectId) });
    },
  });
}

/**
 * Optimistic status update. The mutation:
 *  1. Cancels in-flight queries for this project's tasks
 *  2. Snapshots EVERY cached filter combination for this project's tasks
 *  3. Optimistically updates all of them in place
 *  4. On error, restores every snapshot (per-filter cache-safe)
 *  5. On settled, invalidates so stale data doesn't linger
 *
 * Matches the pattern locked in docs/FRONTEND_DESIGN.md.
 */
export function useUpdateTaskStatus(projectId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ id, status }: { id: string; status: TaskStatus }) =>
      api.patch<Task>(`/tasks/${id}`, { status }),

    onMutate: async ({ id, status }) => {
      await queryClient.cancelQueries({ queryKey: tasksKey(projectId) });

      const previous = queryClient.getQueriesData<PaginatedTasks>({
        queryKey: tasksKey(projectId),
      });

      queryClient.setQueriesData<PaginatedTasks>(
        { queryKey: tasksKey(projectId) },
        (old) => {
          if (!old) return old;
          return {
            ...old,
            tasks: old.tasks.map((t) => (t.id === id ? { ...t, status } : t)),
          };
        },
      );

      return { previous };
    },

    onError: (_err, _vars, context) => {
      context?.previous.forEach(([key, data]) => {
        queryClient.setQueryData(key, data);
      });
    },

    onSettled: () => {
      queryClient.invalidateQueries({ queryKey: tasksKey(projectId) });
      queryClient.invalidateQueries({ queryKey: projectKeys.stats(projectId) });
    },
  });
}

export function useDeleteTask(projectId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => api.delete(`/tasks/${id}`),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: tasksKey(projectId) });
      queryClient.invalidateQueries({ queryKey: projectKeys.stats(projectId) });
    },
  });
}
